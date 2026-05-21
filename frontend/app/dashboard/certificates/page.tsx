"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Award, Download, ShieldCheck, Search, FileDown, Calendar, AlertCircle, Copy, Check } from "lucide-react";
import { apiRequest, getAccessToken } from "@/lib/api";
import { Certificate } from "@/types";
import Link from "next/link";

export default function CertificatesPage() {
	const router = useRouter();
	const [certificates, setCertificates] = useState<Certificate[]>([]);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState<string | null>(null);

	// Verification Panel States
	const [verifyCode, setVerifyCode] = useState("");
	const [verifying, setVerifying] = useState(false);
	const [verificationResult, setVerificationResult] = useState<any | null>(null);
	const [verificationError, setVerificationError] = useState<string | null>(null);

	// Clipboard state
	const [copiedId, setCopiedId] = useState<string | null>(null);

	useEffect(() => {
		if (!getAccessToken()) {
			router.push("/auth/login");
			return;
		}
		fetchCertificates();
	}, []);

	const fetchCertificates = async () => {
		try {
			setLoading(true);
			setError(null);
			const certs = await apiRequest<Certificate[]>("/certificates");
			setCertificates(certs);
		} catch (err: any) {
			console.error(err);
			setError(err.error || "Failed to load certificates collection.");
		} finally {
			setLoading(false);
		}
	};

	const handleVerify = async (e: React.FormEvent) => {
		e.preventDefault();
		if (!verifyCode.trim()) return;

		try {
			setVerifying(true);
			setVerificationError(null);
			setVerificationResult(null);

			// Public verify call
			const result = await apiRequest<any>(`/certificates/verify/${verifyCode.trim()}`);
			setVerificationResult(result);
		} catch (err: any) {
			console.error(err);
			setVerificationError(err.error || "No credentials matching this identifier found in active STTAR registries.");
		} finally {
			setVerifying(false);
		}
	};

	const copyToClipboard = (text: string, id: string) => {
		navigator.clipboard.writeText(text);
		setCopiedId(id);
		setTimeout(() => setCopiedId(null), 2000);
	};

	if (loading) {
		return (
			<div className="flex h-[60vh] w-full items-center justify-center">
				<div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
			</div>
		);
	}

	return (
		<div className="space-y-8 animate-in fade-in duration-500 pb-12">
			
			{/* Header */}
			<div className="flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
				<div>
					<h1 className="font-display text-3xl font-extrabold tracking-tight text-white flex items-center gap-2">
						Professional Credentials <Award className="text-amber-400" />
					</h1>
					<p className="text-sm text-muted-foreground mt-1">
						Access your signed certificates of excellence, download vector PDFs, or verify credentials authenticity.
					</p>
				</div>
			</div>

			{/* Core Grid */}
			<div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
				
				{/* Left Columns: Certificates Grid */}
				<div className="lg:col-span-2 space-y-6">
					<div className="flex items-center justify-between border-b border-zinc-900 pb-4">
						<h2 className="font-display text-lg font-bold text-white">Your Certificate Collections</h2>
						<span className="text-xs text-muted-foreground bg-zinc-900 border border-zinc-800 px-3 py-1.5 rounded-xl font-bold">
							{certificates.length} Issued Modules
						</span>
					</div>

					{error && (
						<div className="p-4 bg-red-500/10 border border-red-500/20 text-red-400 rounded-2xl text-xs flex items-center gap-2">
							<AlertCircle size={16} className="shrink-0" />
							<span>{error}</span>
						</div>
					)}

					{certificates.length === 0 ? (
						<div className="glass rounded-2xl p-12 text-center border border-zinc-800/80 bg-zinc-950/10">
							<Award className="mx-auto text-zinc-700 mb-4" size={48} />
							<h3 className="text-sm font-semibold text-white">No Certificates Issued Yet</h3>
							<p className="text-xs text-muted-foreground mt-2 max-w-sm mx-auto leading-relaxed">
								Certificates of Excellence are auto-generated when you clear a course module assessment, submit post-workshop feedback, and log 80%+ session attendance.
							</p>
							<Link
								href="/training"
								className="mt-6 inline-flex bg-zinc-800 hover:bg-zinc-700 text-white font-semibold text-xs px-4 py-2.5 rounded-xl transition duration-200"
							>
								Browse Available Courses
							</Link>
						</div>
					) : (
						<div className="grid grid-cols-1 gap-6">
							{certificates.map((cert) => (
								<div 
									key={cert.id} 
									className="glass card-glow rounded-2xl border-2 border-amber-500/20 bg-zinc-950/20 p-5 md:p-6 flex flex-col gap-6 md:flex-row md:items-center justify-between overflow-hidden relative"
								>
									{/* Decorative elegant background gold border */}
									<div className="absolute top-0 left-0 w-1.5 h-full bg-gradient-to-b from-amber-400 to-yellow-600" />
									
									<div className="space-y-4">
										<div>
											<span className="text-[9px] uppercase font-bold tracking-widest text-amber-400 flex items-center gap-1">
												<ShieldCheck size={11} /> STTAR Certified Educator
											</span>
											<h3 className="font-display text-base font-extrabold text-white mt-1.5">
												{cert.training_title}
											</h3>
											<p className="text-[11px] text-zinc-400 mt-1">
												Awarded to: <span className="text-zinc-200 font-semibold">{cert.recipient_name}</span>
											</p>
										</div>

										<div className="flex flex-wrap gap-4 text-[10px] text-zinc-500">
											<div className="flex items-center gap-1.5">
												<Calendar size={13} className="text-zinc-600" />
												<span>Issued on: {new Date(cert.issued_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}</span>
											</div>
											<div className="flex items-center gap-1.5">
												<ShieldCheck size={13} className="text-zinc-600" />
												<span>Code: <span className="text-zinc-400 font-semibold font-mono">{cert.certificate_code}</span></span>
											</div>
										</div>
									</div>

									{/* Quick Action Stubs */}
									<div className="flex items-center gap-3 shrink-0">
										<button
											onClick={() => copyToClipboard(cert.certificate_code, cert.id)}
											className="bg-zinc-900 hover:bg-zinc-850 border border-zinc-800 text-zinc-400 hover:text-white p-2.5 rounded-xl transition flex items-center justify-center gap-1.5 text-xs font-semibold"
											title="Copy Code"
										>
											{copiedId === cert.id ? (
												<>
													<Check size={14} className="text-emerald-400" />
													<span className="text-emerald-400 text-[10px]">Copied</span>
												</>
											) : (
												<>
													<Copy size={14} />
													<span className="text-[10px]">Copy Code</span>
												</>
											)}
										</button>

										<a
											href={cert.download_url}
											target="_blank"
											rel="noopener noreferrer"
											className="bg-primary hover:bg-primary/95 text-white font-bold text-xs px-4 py-2.5 rounded-xl transition flex items-center gap-1.5"
										>
											Download PDF <Download size={14} />
										</a>
									</div>

								</div>
							))}
						</div>
					)}
				</div>

				{/* Right Column: Public verification desk */}
				<div className="space-y-6">
					
					{/* Verification box */}
					<div className="glass rounded-2xl p-6 border border-zinc-800/80 bg-zinc-950/40 space-y-6">
						<div>
							<h3 className="font-display text-base font-bold text-white flex items-center gap-1.5">
								<ShieldCheck className="text-primary" size={18} /> Public Registry Desk
							</h3>
							<p className="text-[11px] text-muted-foreground mt-1">
								Key in any STTAR Certificate Code to verify authenticity, recipient details, and status.
							</p>
						</div>

						<form onSubmit={handleVerify} className="space-y-3">
							<div className="relative">
								<input
									type="text"
									value={verifyCode}
									onChange={(e) => setVerifyCode(e.target.value)}
									placeholder="e.g. STTAR-2026-A1B2C3D4"
									className="w-full bg-zinc-950/60 border border-zinc-800 rounded-xl py-3 pl-9 pr-4 text-xs text-white placeholder-zinc-600 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/20 transition uppercase"
								/>
								<Search className="absolute left-3.5 top-3.5 text-zinc-600" size={14} />
							</div>

							<button
								type="submit"
								disabled={verifying || !verifyCode.trim()}
								className="w-full bg-primary hover:bg-primary/95 text-white font-bold text-xs py-3 rounded-xl transition flex items-center justify-center gap-1.5 disabled:opacity-50 cursor-pointer"
							>
								{verifying ? "Verifying..." : "Verify Credentials"}
							</button>
						</form>

						{/* Verification Results display */}
						{verificationResult && (
							<div className="p-4 bg-emerald-500/5 border border-emerald-500/20 rounded-2xl text-left space-y-4 animate-in fade-in slide-in-from-top-2 duration-300">
								<div className="flex items-center gap-1.5 text-emerald-400 font-bold text-[10px] uppercase">
									<ShieldCheck size={14} /> Verified Registry Match
								</div>
								
								<div className="space-y-3 text-[11px]">
									<div>
										<span className="text-zinc-500 font-semibold">Recipient Name</span>
										<p className="text-white font-bold text-xs mt-0.5">{verificationResult.recipient_name}</p>
									</div>
									<div>
										<span className="text-zinc-500 font-semibold">Certification Module</span>
										<p className="text-white font-semibold mt-0.5">{verificationResult.training_title}</p>
									</div>
									<div>
										<span className="text-zinc-500 font-semibold">Registry Code</span>
										<p className="text-zinc-300 font-mono mt-0.5">{verificationResult.certificate_code}</p>
									</div>
									<div>
										<span className="text-zinc-500 font-semibold">Issued Date</span>
										<p className="text-zinc-300 mt-0.5">{new Date(verificationResult.issued_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}</p>
									</div>
								</div>

								{verificationResult.download_url && (
									<a
										href={verificationResult.download_url}
										target="_blank"
										rel="noopener noreferrer"
										className="w-full mt-2 bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-white font-bold text-[10px] py-2 rounded-lg text-center flex items-center justify-center gap-1.5 transition"
									>
										Open Physical Copy <FileDown size={12} />
									</a>
								)}
							</div>
						)}

						{verificationError && (
							<div className="p-4 bg-amber-500/5 border border-amber-500/20 text-amber-400 rounded-2xl text-left text-[11px] leading-relaxed space-y-2 animate-in fade-in slide-in-from-top-2 duration-300">
								<div className="flex items-center gap-1 text-[10px] font-bold uppercase">
									<AlertCircle size={14} /> Verification Unmatched
								</div>
								<p>{verificationError}</p>
							</div>
						)}

					</div>

				</div>

			</div>

		</div>
	);
}
