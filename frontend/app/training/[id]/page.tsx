"use client";

import { useEffect, useState } from "react";
import { useRouter, useParams } from "next/navigation";
import { 
  ArrowLeft, 
  Calendar, 
  Clock, 
  Video, 
  Lock, 
  CheckCircle2, 
  User, 
  Tag, 
  AlertCircle,
  HelpCircle,
  ExternalLink,
  Play,
  FileText,
  Download
} from "lucide-react";
import { apiRequest, getAccessToken } from "@/lib/api";
import { Training, Enrollment } from "@/types";
import Link from "next/link";
import PaymentModal from "@/components/payment-modal";

export default function TrainingDetailPage() {
  const router = useRouter();
  const { id } = useParams();
  const [training, setTraining] = useState<Training | null>(null);
  const [enrollment, setEnrollment] = useState<Enrollment | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);
  
  // Recordings and Resources States
  const [recordings, setRecordings] = useState<any[]>([]);
  const [resources, setResources] = useState<any[]>([]);
  const [downloadingResourceId, setDownloadingResourceId] = useState<string | null>(null);

  // Payment Modal Trigger States
  const [checkoutEnrollmentId, setCheckoutEnrollmentId] = useState<string | null>(null);

  // Coupon States
  const [couponCode, setCouponCode] = useState("");
  const [applyingCoupon, setApplyingCoupon] = useState(false);
  const [couponError, setCouponError] = useState<string | null>(null);
  const [couponSuccess, setCouponSuccess] = useState<string | null>(null);

  const handleApplyCoupon = async () => {
    if (!enrollment || !couponCode) return;
    try {
      setApplyingCoupon(true);
      setCouponError(null);
      setCouponSuccess(null);

      const res = await apiRequest<{ message: string; final_price: number }>(
        `/enrollments/${enrollment.id}/coupon`,
        {
          method: "POST",
          body: JSON.stringify({ code: couponCode }),
        }
      );

      setCouponSuccess(res.message || "Coupon applied successfully!");
      setCouponCode("");
      
      // Refresh details to get new enrollment state
      fetchData();
    } catch (err: any) {
      setCouponError(err.error || "Failed to apply coupon.");
    } finally {
      setApplyingCoupon(false);
    }
  };

  useEffect(() => {
    if (!getAccessToken()) {
      router.push("/auth/login");
      return;
    }
    fetchData();
  }, [id]);

  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);

      // Fetch training details
      const trainingData = await apiRequest<Training>(`/trainings/${id}`);
      setTraining(trainingData);

      // Check if user is enrolled
      const enrollments = await apiRequest<Enrollment[]>("/enrollments/me").catch(() => []);
      const userEnrollment = enrollments.find(e => e.training_id === id);
      if (userEnrollment) {
        setEnrollment(userEnrollment);
        
        // Fetch recordings
        const recordingsData = await apiRequest<any[]>(`/trainings/${id}/recordings`).catch(() => []);
        setRecordings(recordingsData);

        // Fetch resources
        const resourcesData = await apiRequest<any[]>(`/trainings/${id}/resources`).catch(() => []);
        setResources(resourcesData);
      }
    } catch (err: any) {
      console.error(err);
      setError(err.error || "Failed to load training details.");
    } finally {
      setLoading(false);
    }
  };

  const handleDownloadResource = async (resourceId: string) => {
    try {
      setDownloadingResourceId(resourceId);
      const res = await apiRequest<{ download_url: string }>(`/resources/${resourceId}/download`);
      if (res && res.download_url) {
        window.open(res.download_url, "_blank");
      }
    } catch (err: any) {
      alert(err.error || "Failed to retrieve download link.");
    } finally {
      setDownloadingResourceId(null);
    }
  };

  const handleEnroll = async () => {
    if (!training) return;
    try {
      setSubmitting(true);
      setError(null);
      
      const res = await apiRequest<Enrollment>(`/trainings/${id}/enroll`, {
        method: "POST"
      });

      setEnrollment(res);

      if (res.status === "enrolled" && res.payment_status === "paid") {
        setSuccessMsg("Successfully enrolled! You now have full access to this course.");
      } else {
        // Trigger the Razorpay Checkout Modal right here on this screen!
        setCheckoutEnrollmentId(res.id);
      }

    } catch (err: any) {
      setError(err.error || "Failed to enroll. Please try again.");
    } finally {
      setSubmitting(false);
    }
  };

  const handlePaymentSuccess = () => {
    setCheckoutEnrollmentId(null);
    setSuccessMsg("Successfully enrolled! Payment verified and credentials active.");
    fetchData();
  };

  if (loading) {
    return (
      <div className="flex h-[60vh] w-full items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
      </div>
    );
  }

  if (error && !training) {
    return (
      <div className="glass rounded-2xl p-8 max-w-xl mx-auto text-center border border-red-500/20 mt-10">
        <AlertCircle className="mx-auto text-red-400 mb-4" size={40} />
        <h3 className="text-lg font-bold text-white">Error Loading Page</h3>
        <p className="text-xs text-muted-foreground mt-2">{error}</p>
        <Link 
          href="/training"
          className="mt-6 inline-flex bg-zinc-800 hover:bg-zinc-700 text-white font-semibold text-xs px-4 py-2.5 rounded-xl transition duration-200"
        >
          Return to Browse
        </Link>
      </div>
    );
  }

  if (!training) return null;

  const isEnrolled = enrollment?.status === "enrolled";

  return (
    <div className="space-y-8 animate-in fade-in duration-500">
      
      {/* Back button */}
      <div>
        <Link 
          href="/training"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-zinc-400 hover:text-white transition"
        >
          <ArrowLeft size={14} /> Back to Browse
        </Link>
      </div>

      {/* Grid container */}
      <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
        
        {/* Left 2 Cols: Details & Sessions */}
        <div className="space-y-8 lg:col-span-2">
          
          {/* Main Course Info Card */}
          <div className="glass rounded-2xl p-6 md:p-8 border border-zinc-800/80 bg-zinc-950/20">
            <div className="flex items-center gap-2">
              <span className="px-2.5 py-0.5 rounded-full border border-primary/20 bg-primary/10 text-primary text-[10px] font-extrabold uppercase tracking-wider">
                {training.category}
              </span>
              <span className="text-[10px] text-zinc-500 uppercase tracking-widest font-bold">
                STTAR certified
              </span>
            </div>
            
            <h1 className="font-display text-2xl md:text-3xl font-extrabold text-white tracking-tight mt-4">
              {training.title}
            </h1>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-6 border-t border-b border-zinc-800/60 py-5 text-xs text-zinc-400">
              <div className="flex items-center gap-2.5">
                <User size={16} className="text-zinc-500" />
                <span>Trainer: <span className="text-zinc-200 font-semibold">{training.trainer_name || "Faculty Specialist"}</span></span>
              </div>
              <div className="flex items-center gap-2.5">
                <Calendar size={16} className="text-zinc-500" />
                <span>
                  Duration: {new Date(training.start_date).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })} - {new Date(training.end_date).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
                </span>
              </div>
            </div>

            <div className="mt-6 space-y-4">
              <h3 className="font-display text-base font-bold text-white">Course Overview</h3>
              <p className="text-xs text-muted-foreground leading-relaxed whitespace-pre-line">
                {training.description}
              </p>
            </div>
          </div>

          {/* Session Outline */}
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="font-display text-lg font-bold text-white">Training Sessions Outline</h3>
              <span className="text-xs text-muted-foreground">
                {training.sessions?.length || 0} Scheduled Sessions
              </span>
            </div>

            {(!training.sessions || training.sessions.length === 0) ? (
              <div className="glass rounded-2xl p-6 text-center text-xs text-muted-foreground border border-zinc-800/80">
                No active training sessions schedule declared for this module.
              </div>
            ) : (
              <div className="flex flex-col gap-4">
                {training.sessions.map((session, index) => {
                  const startTime = new Date(session.start_time);
                  const endTime = new Date(session.end_time);
                  
                  return (
                    <div 
                      key={session.id} 
                      className="glass card-glow rounded-2xl p-5 border border-zinc-800/80 bg-zinc-950/10 flex flex-col justify-between gap-4 md:flex-row md:items-center"
                    >
                      <div className="space-y-1.5">
                        <div className="flex items-center gap-2">
                          <span className="text-xs font-bold text-primary">Session {index + 1}</span>
                          <span className="text-zinc-600 font-bold">•</span>
                          <span className="text-[10px] text-zinc-500">
                            {startTime.toLocaleDateString([], { weekday: "short", month: "short", day: "numeric" })}
                          </span>
                        </div>
                        <h4 className="text-sm font-bold text-white">{session.title}</h4>
                        <p className="text-xs text-muted-foreground max-w-lg">
                          {session.description || "In-depth interactive discussion, live workshop Q&A, and practical implementation checklist."}
                        </p>
                      </div>

                      <div className="shrink-0 flex flex-col gap-2.5 items-end">
                        <span className="text-[10px] text-zinc-400 flex items-center gap-1">
                          <Clock size={12} className="text-zinc-500" />
                          {startTime.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })} - {endTime.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
                        </span>
                        
                        {isEnrolled ? (
                          session.meet_link ? (
                            <a
                              href={session.meet_link}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="bg-cyan-600/20 hover:bg-cyan-600/30 text-cyan-300 border border-cyan-500/20 text-xs font-semibold px-3 py-1.5 rounded-lg flex items-center gap-1 transition"
                            >
                              Join Live Class <ExternalLink size={12} />
                            </a>
                          ) : (
                            <span className="text-[10px] text-zinc-500 bg-zinc-900/60 border border-zinc-800 px-2.5 py-1.5 rounded-lg">
                              Link Pending
                            </span>
                          )
                        ) : (
                          <span className="text-[10px] text-zinc-500 bg-zinc-900/60 border border-zinc-800 px-2.5 py-1.5 rounded-lg flex items-center gap-1">
                            <Lock size={10} /> Enrolled only
                          </span>
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Recordings and Resources Sections for Enrolled Users */}
          {isEnrolled && (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mt-8">
              
              {/* Recordings Card */}
              <div className="space-y-4">
                <h3 className="font-display text-base font-bold text-white flex items-center gap-2">
                  <Video size={18} className="text-primary" /> Recording Archives
                </h3>
                {recordings.length === 0 ? (
                  <div className="glass rounded-2xl p-5 text-center text-xs text-muted-foreground border border-zinc-800/80 bg-zinc-950/5">
                    No recordings uploaded yet. They will appear here after the live sessions.
                  </div>
                ) : (
                  <div className="space-y-3">
                    {recordings.map((rec) => (
                      <div 
                        key={rec.id}
                        className="glass rounded-xl p-4 border border-zinc-800/60 bg-zinc-950/20 flex items-center justify-between hover:border-primary/30 transition duration-200"
                      >
                        <div className="space-y-1">
                          <h4 className="text-xs font-bold text-white line-clamp-1">{rec.title}</h4>
                          <p className="text-[10px] text-zinc-500">
                            Duration: {Math.round(rec.duration / 60)} mins
                          </p>
                        </div>
                        <Link
                          href={`/training/${training.id}/watch/${rec.id}`}
                          className="bg-primary/10 hover:bg-primary/20 text-primary border border-primary/20 text-[10px] font-bold px-3 py-1.5 rounded-lg flex items-center gap-1 transition"
                        >
                          <Play size={10} className="fill-primary" /> Play
                        </Link>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {/* Resources Card */}
              <div className="space-y-4">
                <h3 className="font-display text-base font-bold text-white flex items-center gap-2">
                  <FileText size={18} className="text-cyan-400" /> Educational Resources
                </h3>
                {resources.length === 0 ? (
                  <div className="glass rounded-2xl p-5 text-center text-xs text-muted-foreground border border-zinc-800/80 bg-zinc-950/5">
                    No downloadable reading materials or PDFs available yet.
                  </div>
                ) : (
                  <div className="space-y-3">
                    {resources.map((res) => (
                      <div 
                        key={res.id}
                        className="glass rounded-xl p-4 border border-zinc-800/60 bg-zinc-950/20 flex items-center justify-between hover:border-cyan-500/30 transition duration-200"
                      >
                        <div className="space-y-1">
                          <h4 className="text-xs font-bold text-white line-clamp-1">{res.title}</h4>
                          <span className="text-[9px] uppercase tracking-wider px-1.5 py-0.5 rounded bg-zinc-900 border border-zinc-800 text-zinc-400">
                            {res.access_level}
                          </span>
                        </div>
                        <button
                          onClick={() => handleDownloadResource(res.id)}
                          disabled={downloadingResourceId === res.id}
                          className="bg-cyan-500/10 hover:bg-cyan-500/20 text-cyan-400 border border-cyan-500/20 text-[10px] font-bold px-3 py-1.5 rounded-lg flex items-center gap-1 transition disabled:opacity-50"
                        >
                          {downloadingResourceId === res.id ? (
                            "Loading..."
                          ) : (
                            <>
                              <Download size={10} /> Download
                            </>
                          )}
                        </button>
                      </div>
                    ))}
                  </div>
                )}
              </div>

            </div>
          )}

        </div>

        {/* Right 1 Col: Enrollment Status Checkout */}
        <div className="space-y-6">
          
          <div className="glass rounded-2xl p-6 border border-zinc-800/80 bg-zinc-950/40 space-y-6">
            <h3 className="font-display text-base font-bold text-white">Enrollment Status</h3>

            {successMsg && (
              <div className="p-3 bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 rounded-xl text-xs font-medium flex items-center gap-2">
                <CheckCircle2 size={16} className="shrink-0" />
                <span>{successMsg}</span>
              </div>
            )}

            {error && (
              <div className="p-3 bg-red-500/10 border border-red-500/20 text-red-400 rounded-xl text-xs font-medium flex items-center gap-2">
                <AlertCircle size={16} className="shrink-0" />
                <span>{error}</span>
              </div>
            )}

            <div className="space-y-4 border-b border-zinc-800/60 pb-5">
              <div className="flex items-center justify-between text-xs">
                <span className="text-zinc-500 font-semibold uppercase">Pricing model</span>
                <span className="text-white font-extrabold text-sm flex items-center gap-1">
                  <Tag size={14} className="text-primary" />
                  {training.price > 0 ? `₹${training.price.toLocaleString("en-IN")}` : "FREE"}
                </span>
              </div>

              <div className="flex items-center justify-between text-xs">
                <span className="text-zinc-500 font-semibold uppercase">Certificate issue</span>
                <span className="text-emerald-400 font-bold">Auto-issued</span>
              </div>
            </div>

            {isEnrolled ? (
              <div className="space-y-4">
                <div className="p-4 bg-emerald-500/5 border border-emerald-500/10 text-emerald-400 rounded-2xl text-center space-y-2">
                  <CheckCircle2 size={32} className="mx-auto text-emerald-400" />
                  <h4 className="text-xs font-bold text-white">You are Enrolled</h4>
                  <p className="text-[10px] text-muted-foreground leading-relaxed">
                    You have active access credentials. Click calendar links in the outlines to join the meet sessions.
                  </p>
                </div>

                <div className="grid grid-cols-2 gap-2 text-center">
                  <Link
                    href={`/training/${training.id}/feedback`}
                    className="bg-zinc-900 border border-zinc-800 hover:border-zinc-700 text-zinc-300 hover:text-white text-[11px] font-semibold py-2.5 rounded-xl transition flex items-center justify-center gap-1"
                  >
                    Feedback
                  </Link>
                  <Link
                    href={`/training/${training.id}/assessment`}
                    className="bg-amber-500/10 border border-amber-500/20 hover:bg-amber-500/20 text-amber-300 text-[11px] font-semibold py-2.5 rounded-xl transition flex items-center justify-center gap-1"
                  >
                    Graduation Quiz
                  </Link>
                </div>

                <Link
                  href="/dashboard"
                  className="w-full block bg-zinc-800 hover:bg-zinc-700 text-white text-xs font-bold py-3 rounded-xl text-center transition"
                >
                  Go to Dashboard
                </Link>
              </div>
            ) : enrollment?.status === "pending" ? (
              <div className="space-y-4">
                <div className="p-4 bg-amber-500/5 border border-amber-500/10 text-amber-400 rounded-2xl text-center space-y-2">
                  <AlertCircle size={32} className="mx-auto text-amber-400" />
                  <h4 className="text-xs font-bold text-white">Enrollment Pending</h4>
                  <p className="text-[10px] text-muted-foreground leading-relaxed">
                    You have generated an order. Complete checkout to activate your seat details.
                  </p>
                </div>

                {/* Coupon Code Section */}
                <div className="p-4 rounded-xl border border-zinc-800 bg-zinc-950/20 space-y-3">
                  <h4 className="text-xs font-bold text-white flex items-center gap-1.5">
                    <Tag size={13} className="text-primary" /> Apply Promo Code
                  </h4>
                  <div className="flex gap-2">
                    <input
                      type="text"
                      placeholder="ENTER CODE"
                      value={couponCode}
                      onChange={(e) => setCouponCode(e.target.value.toUpperCase())}
                      disabled={applyingCoupon}
                      className="bg-zinc-900 border border-zinc-800 text-white rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-primary/50 w-full placeholder:text-zinc-600 font-mono font-bold"
                    />
                    <button
                      onClick={handleApplyCoupon}
                      disabled={applyingCoupon || !couponCode}
                      className="bg-primary/20 hover:bg-primary/30 text-primary border border-primary/30 text-xs font-bold px-3 py-1.5 rounded-lg transition disabled:opacity-50 shrink-0"
                    >
                      {applyingCoupon ? "Applying..." : "Apply"}
                    </button>
                  </div>
                  {couponError && (
                    <p className="text-[10px] text-rose-400 flex items-center gap-1">
                      <AlertCircle size={10} className="shrink-0" /> {couponError}
                    </p>
                  )}
                  {couponSuccess && (
                    <p className="text-[10px] text-emerald-400 flex items-center gap-1">
                      <CheckCircle2 size={10} className="shrink-0" /> {couponSuccess}
                    </p>
                  )}
                </div>

                <button
                  onClick={() => setCheckoutEnrollmentId(enrollment.id)}
                  className="w-full bg-primary hover:bg-primary/95 text-white text-xs font-bold py-3 rounded-xl text-center transition cursor-pointer"
                >
                  Pay Now (₹{enrollment.price_paid.toLocaleString("en-IN")})
                </button>
              </div>
            ) : (
              <div className="space-y-4">
                <button
                  onClick={handleEnroll}
                  disabled={submitting}
                  className="w-full bg-primary hover:bg-primary/95 text-white text-xs font-bold py-3 rounded-xl transition cursor-pointer flex items-center justify-center gap-1.5 disabled:opacity-50"
                >
                  {submitting ? "Processing..." : training.price > 0 ? `Enroll & Pay` : "Enroll Instantly"}
                </button>
                <p className="text-[10px] text-zinc-500 text-center leading-relaxed">
                  By clicking enroll, you agree to STTAR Unified Platform workshop guidelines, attendance requirements, and refund policies.
                </p>
              </div>
            )}
          </div>

          {/* Need help support section */}
          <div className="glass rounded-2xl p-5 border border-zinc-800/80 bg-zinc-950/20 flex gap-3.5">
            <div className="p-2 bg-primary/10 rounded-xl text-primary shrink-0 h-fit">
              <HelpCircle size={18} />
            </div>
            <div className="space-y-1">
              <h4 className="text-xs font-bold text-white">Need Workshop Support?</h4>
              <p className="text-[10px] leading-relaxed text-muted-foreground">
                Having troubles in enrolling? Reach out to our training operations desk at <span className="text-zinc-300 font-semibold">support@sttar.in</span>.
              </p>
            </div>
          </div>

        </div>

      </div>

      {/* Embedded Secure Checkout Overlay */}
      <PaymentModal 
        enrollmentId={checkoutEnrollmentId || ""}
        isOpen={checkoutEnrollmentId !== null}
        onClose={() => setCheckoutEnrollmentId(null)}
        onSuccess={handlePaymentSuccess}
      />

    </div>
  );
}
