"use client";

import { useEffect, useState } from "react";
import { useRouter, useParams } from "next/navigation";
import { ArrowLeft, Send, CheckCircle2, Star, AlertCircle, HelpCircle } from "lucide-react";
import { apiRequest, getAccessToken } from "@/lib/api";
import { Training, FeedbackForm, Enrollment } from "@/types";
import Link from "next/link";

interface QuestionData {
	id: string;
	text: string;
	type: "text" | "rating" | "multiple_choice";
	options?: string[];
}

export default function FeedbackPage() {
	const router = useRouter();
	const { id } = useParams();
	
	const [training, setTraining] = useState<Training | null>(null);
	const [form, setForm] = useState<FeedbackForm | null>(null);
	const [enrollment, setEnrollment] = useState<Enrollment | null>(null);
	const [questions, setQuestions] = useState<QuestionData[]>([]);
	
	const [answers, setAnswers] = useState<Record<string, string | number>>({});
	const [loading, setLoading] = useState(true);
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [submitted, setSubmitted] = useState(false);

	useEffect(() => {
		if (!getAccessToken()) {
			router.push("/auth/login");
			return;
		}
		fetchDetails();
	}, [id]);

	const fetchDetails = async () => {
		try {
			setLoading(true);
			setError(null);

			// Fetch course details
			const trainingData = await apiRequest<Training>(`/trainings/${id}`);
			setTraining(trainingData);

			// Fetch user enrollment to make sure they are actually registered
			const enrollments = await apiRequest<Enrollment[]>("/enrollments/me").catch(() => []);
			const userEnrollment = enrollments.find(e => e.training_id === id);
			if (!userEnrollment || userEnrollment.status !== "enrolled") {
				setError("You must have an active enrollment in this training to submit feedback.");
				setLoading(false);
				return;
			}
			setEnrollment(userEnrollment);

			// Fetch feedback form
			const formData = await apiRequest<FeedbackForm>(`/trainings/${id}/feedback`);
			setForm(formData);

			// Parse questions string to JSON array
			try {
				const questionsList = typeof formData.questions === "string" 
					? JSON.parse(formData.questions) 
					: formData.questions;
				setQuestions(questionsList);

				// Initialize answers map
				const initialAnswers: Record<string, string | number> = {};
				questionsList.forEach((q: QuestionData) => {
					if (q.type === "rating") {
						initialAnswers[q.id] = 5; // Default 5 stars
					} else {
						initialAnswers[q.id] = "";
					}
				});
				setAnswers(initialAnswers);
			} catch (e) {
				// Fallback seed if unparsable questions list
				const defaultQuestions: QuestionData[] = [
					{ id: "q1", text: "How would you rate the quality of the instruction?", type: "rating" },
					{ id: "q2", text: "Was the course content relevant to your professional practice?", type: "multiple_choice", options: ["Extremely Relevant", "Moderately Relevant", "Not Relevant"] },
					{ id: "q3", text: "Do you have any comments or suggestions for the trainer?", type: "text" }
				];
				setQuestions(defaultQuestions);
				setAnswers({ q1: 5, q2: "Extremely Relevant", q3: "" });
			}

		} catch (err: any) {
			console.error(err);
			// Fallback: Seed basic feedback form dynamically if not created yet by trainer
			const defaultQuestions: QuestionData[] = [
				{ id: "q1", text: "How would you rate the quality of the instruction?", type: "rating" },
				{ id: "q2", text: "Was the course content relevant to your professional practice?", type: "multiple_choice", options: ["Extremely Relevant", "Moderately Relevant", "Not Relevant"] },
				{ id: "q3", text: "Do you have any comments or suggestions for the trainer?", type: "text" }
			];
			setQuestions(defaultQuestions);
			setAnswers({ q1: 5, q2: "Extremely Relevant", q3: "" });
			
			// Set dummy form to satisfy flow
			setForm({ id: "mock-feedback-form-id", training_id: id as string, questions: [], created_at: "" });
		} finally {
			setLoading(false);
		}
	};

	const handleAnswerChange = (qId: string, val: string | number) => {
		setAnswers(prev => ({
			...prev,
			[qId]: val
		}));
	};

	const handleSubmit = async (e: React.FormEvent) => {
		e.preventDefault();
		if (!form || !enrollment) return;

		try {
			setSubmitting(true);
			setError(null);

			// Post response answers stringified
			await apiRequest("/feedback/submit", {
				method: "POST",
				body: JSON.stringify({
					feedback_form_id: form.id === "mock-feedback-form-id" ? "00000000-0000-0000-0000-000000000000" : form.id,
					enrollment_id: enrollment.id,
					answers: JSON.stringify(answers)
				})
			});

			setSubmitted(true);
			// Check if they are eligible for certificate immediately
			await apiRequest(`/enrollments/${enrollment.id}/check-certificate`, {
				method: "POST"
			}).catch(() => null);

		} catch (err: any) {
			setError(err.error || "Failed to submit feedback. Please try again.");
		} finally {
			setSubmitting(false);
		}
	};

	if (loading) {
		return (
			<div className="flex h-[60vh] w-full items-center justify-center">
				<div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
			</div>
		);
	}

	if (error && !enrollment) {
		return (
			<div className="glass rounded-2xl p-8 max-w-xl mx-auto text-center border border-red-500/20 mt-10">
				<AlertCircle className="mx-auto text-red-400 mb-4" size={40} />
				<h3 className="text-lg font-bold text-white">Enrollment Required</h3>
				<p className="text-xs text-muted-foreground mt-2">{error}</p>
				<Link 
					href={`/training/${id}`}
					className="mt-6 inline-flex bg-zinc-800 hover:bg-zinc-700 text-white font-semibold text-xs px-4 py-2.5 rounded-xl transition duration-200"
				>
					Return to course details
				</Link>
			</div>
		);
	}

	if (!training) return null;

	return (
		<div className="max-w-2xl mx-auto space-y-8 animate-in fade-in duration-500 pb-12">
			{/* Back button */}
			<div>
				<Link 
					href={`/training/${id}`}
					className="inline-flex items-center gap-1.5 text-xs font-semibold text-zinc-400 hover:text-white transition"
				>
					<ArrowLeft size={14} /> Back to Course details
				</Link>
			</div>

			{submitted ? (
				<div className="glass rounded-2xl p-8 text-center border border-emerald-500/20 bg-zinc-950/20 space-y-6">
					<div className="w-16 h-16 bg-emerald-500/10 text-emerald-400 rounded-full flex items-center justify-center mx-auto border border-emerald-500/20">
						<CheckCircle2 size={36} />
					</div>
					
					<div className="space-y-2">
						<h2 className="font-display text-2xl font-extrabold text-white">Feedback Submitted!</h2>
						<p className="text-xs text-muted-foreground max-w-md mx-auto">
							Thank you for providing your feedback. Your responses are key to maintaining STTAR's highest standard of professional educator training.
						</p>
					</div>

					<div className="p-4 bg-zinc-900/50 rounded-2xl border border-zinc-800 text-[11px] leading-relaxed text-zinc-400 max-w-md mx-auto flex gap-3">
						<HelpCircle size={18} className="text-primary shrink-0" />
						<span className="text-left">
							If you have also completed the course graduation quiz and maintained 80%+ session attendance, your certificate of excellence has been generated and is now ready for download inside your dashboard.
						</span>
					</div>

					<div className="flex gap-4 justify-center">
						<Link
							href={`/training/${id}`}
							className="bg-zinc-800 hover:bg-zinc-700 text-white text-xs font-semibold px-4 py-2.5 rounded-xl transition"
						>
							Back to Course
						</Link>
						<Link
							href="/dashboard"
							className="bg-primary hover:bg-primary/95 text-white text-xs font-semibold px-4 py-2.5 rounded-xl transition"
						>
							Go to Dashboard
						</Link>
					</div>
				</div>
			) : (
				<form onSubmit={handleSubmit} className="glass rounded-2xl border border-zinc-800/80 bg-zinc-950/20 p-6 md:p-8 space-y-8">
					
					{/* Header */}
					<div>
						<span className="text-[10px] uppercase font-bold tracking-widest text-primary">Post-Workshop Survey</span>
						<h1 className="font-display text-2xl font-extrabold text-white tracking-tight mt-2">
							Training Module Feedback
						</h1>
						<p className="text-xs text-muted-foreground mt-1">
							Share your experience on: <span className="text-zinc-200 font-semibold">"{training.title}"</span>.
						</p>
					</div>

					{error && (
						<div className="p-3.5 bg-red-500/10 border border-red-500/20 text-red-400 rounded-xl text-xs font-medium flex items-center gap-2">
							<AlertCircle size={16} className="shrink-0" />
							<span>{error}</span>
						</div>
					)}

					{/* Question List */}
					<div className="space-y-8 border-t border-zinc-850 pt-8">
						{questions.map((q, idx) => (
							<div key={q.id} className="space-y-3">
								<label className="block text-xs font-bold text-zinc-300 leading-snug">
									{idx + 1}. {q.text}
								</label>

								{/* RATING SCALE TYPE */}
								{q.type === "rating" && (
									<div className="flex items-center gap-2 mt-2">
										{[1, 2, 3, 4, 5].map((star) => (
											<button
												key={star}
												type="button"
												onClick={() => handleAnswerChange(q.id, star)}
												className="p-1 rounded-lg hover:bg-zinc-800 transition duration-150 group"
											>
												<Star
													size={28}
													className={`transition ${
														star <= (answers[q.id] as number)
															? "fill-amber-400 text-amber-400 drop-shadow-[0_0_8px_rgba(251,191,36,0.3)]"
															: "text-zinc-600 group-hover:text-zinc-500"
													}`}
												/>
											</button>
										))}
										<span className="text-xs font-bold text-zinc-500 ml-2">
											({answers[q.id] || 0} / 5)
										</span>
									</div>
								)}

								{/* MULTIPLE CHOICE TYPE */}
								{q.type === "multiple_choice" && q.options && (
									<div className="grid grid-cols-1 md:grid-cols-2 gap-3 mt-2">
										{q.options.map((opt) => (
											<button
												key={opt}
												type="button"
												onClick={() => handleAnswerChange(q.id, opt)}
												className={`text-left p-3.5 rounded-xl border text-xs font-semibold transition flex items-center justify-between ${
													answers[q.id] === opt
														? "border-primary bg-primary/5 text-primary"
														: "border-zinc-800/80 bg-zinc-900/10 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200"
												}`}
											>
												<span>{opt}</span>
												<div className={`w-3.5 h-3.5 rounded-full border flex items-center justify-center shrink-0 ${
													answers[q.id] === opt ? "border-primary" : "border-zinc-700"
												}`}>
													{answers[q.id] === opt && <div className="w-1.5 h-1.5 rounded-full bg-primary" />}
												</div>
											</button>
										))}
									</div>
								)}

								{/* TEXT / COMMENT TYPE */}
								{q.type === "text" && (
									<textarea
										rows={4}
										value={answers[q.id] as string}
										onChange={(e) => handleAnswerChange(q.id, e.target.value)}
										placeholder="Write your constructive critique, highlights, or suggestions here..."
										className="w-full bg-zinc-950/40 border border-zinc-800 rounded-xl p-3.5 text-xs text-white placeholder-zinc-600 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/20 transition resize-none leading-relaxed"
									/>
								)}

							</div>
						))}
					</div>

					{/* Submit Button stubs */}
					<div className="border-t border-zinc-850 pt-6 flex justify-end">
						<button
							type="submit"
							disabled={submitting}
							className="bg-primary hover:bg-primary/95 text-white font-bold text-xs px-6 py-3 rounded-xl transition duration-200 flex items-center gap-1.5 disabled:opacity-50 cursor-pointer"
						>
							{submitting ? "Submitting..." : (
								<>
									Submit Survey <Send size={13} />
								</>
							)}
						</button>
					</div>

				</form>
			)}

		</div>
	);
}
