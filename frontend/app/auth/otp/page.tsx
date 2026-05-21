"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Phone, Lock, AlertCircle, ArrowRight, CheckCircle2 } from "lucide-react";
import { apiRequest, setAccessToken, setRefreshToken, setUserData } from "@/lib/api";

export default function OTPPage() {
  const router = useRouter();
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [step, setStep] = useState<1 | 2>(1); // 1 = enter phone, 2 = enter code
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [mockOtp, setMockOtp] = useState<string | null>(null);

  const handleSendOTP = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setMockOtp(null);

    try {
      const data = await apiRequest<{ message: string; mock_otp?: string }>("/auth/otp/send", {
        method: "POST",
        body: JSON.stringify({ phone }),
      });

      if (data.mock_otp) {
        setMockOtp(data.mock_otp);
      }
      setStep(2);
    } catch (err: any) {
      setError(err.error || "Failed to dispatch verification code.");
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyOTP = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const data = await apiRequest<{
        tokens: { access_token: string; refresh_token: string };
        user: any;
      }>("/auth/otp/verify", {
        method: "POST",
        body: JSON.stringify({ phone, code }),
      });

      setAccessToken(data.tokens.access_token);
      setRefreshToken(data.tokens.refresh_token);
      setUserData(data.user);

      if (data.user.roles.includes("admin")) {
        router.push("/admin");
      } else {
        router.push("/dashboard");
      }
    } catch (err: any) {
      setError(err.error || "Invalid or expired OTP code.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-mesh min-h-screen flex items-center justify-center p-4">
      <div className="glass-premium card-glow w-full max-w-md rounded-2xl p-8 transition-transform duration-300">
        
        {/* Header section */}
        <div className="text-center mb-8">
          <div className="mx-auto h-12 w-12 rounded-xl bg-gradient-to-tr from-primary to-cyan-500 flex items-center justify-center mb-4 shadow-lg shadow-primary/20">
            <Phone className="text-white" size={24} />
          </div>
          <h2 className="font-display text-2xl font-bold tracking-tight text-white">
            OTP Mobile Login
          </h2>
          <p className="text-xs text-muted-foreground mt-2">
            Secure passwordless login via SMS verification
          </p>
        </div>

        {/* Development Helper Box */}
        {mockOtp && (
          <div className="mb-6 rounded-xl border border-cyan-500/20 bg-cyan-500/10 p-4 text-xs text-cyan-300 flex items-start gap-3">
            <CheckCircle2 size={16} className="shrink-0 mt-0.5 text-cyan-400" />
            <div>
              <span className="font-semibold block mb-1">Development Sandbox Mode</span>
              An OTP was printed in logs. For local testing, use code: <strong className="text-sm underline tracking-widest">{mockOtp}</strong>
            </div>
          </div>
        )}

        {error && (
          <div className="mb-6 flex items-center gap-3 rounded-xl border border-rose-500/20 bg-rose-500/10 p-3.5 text-xs text-rose-300 animate-shake">
            <AlertCircle size={16} className="shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {step === 1 ? (
          /* Step 1: Send OTP */
          <form onSubmit={handleSendOTP} className="space-y-5">
            <div>
              <label className="block text-xs font-semibold text-zinc-400 mb-2">Mobile Phone Number</label>
              <div className="relative">
                <Phone className="absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" size={18} />
                <input
                  type="tel"
                  required
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="+919876543210"
                  className="w-full bg-zinc-900/50 border border-zinc-800 rounded-xl py-3 pl-11 pr-4 text-sm text-white placeholder-zinc-500 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 transition duration-200"
                />
              </div>
              <p className="text-[10px] text-zinc-500 mt-2">
                Format must include country code (e.g. +91 for India).
              </p>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-primary hover:bg-primary/95 text-white font-medium text-sm py-3 rounded-xl transition duration-200 flex items-center justify-center gap-2 hover:shadow-lg hover:shadow-primary/20 disabled:opacity-50"
            >
              {loading ? "Requesting..." : "Send Verification Code"}
              {!loading && <ArrowRight size={16} />}
            </button>
          </form>
        ) : (
          /* Step 2: Verify OTP */
          <form onSubmit={handleVerifyOTP} className="space-y-5">
            <div>
              <label className="block text-xs font-semibold text-zinc-400 mb-2">6-Digit OTP Code</label>
              <div className="relative">
                <Lock className="absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" size={18} />
                <input
                  type="text"
                  required
                  maxLength={6}
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  placeholder="000000"
                  className="w-full bg-zinc-900/50 border border-zinc-800 rounded-xl py-3 pl-11 pr-4 text-sm text-white placeholder-zinc-500 tracking-[0.4em] text-center focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 transition duration-200"
                />
              </div>
              <p className="text-[10px] text-zinc-500 mt-2 text-center">
                Enter the verification code sent to {phone}.
              </p>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-cyan-600 hover:bg-cyan-500 text-white font-medium text-sm py-3 rounded-xl transition duration-200 flex items-center justify-center gap-2 hover:shadow-lg hover:shadow-cyan-600/20 disabled:opacity-50"
            >
              {loading ? "Verifying..." : "Verify Code & Log In"}
              {!loading && <ArrowRight size={16} />}
            </button>

            <button
              type="button"
              onClick={() => { setStep(1); setMockOtp(null); }}
              className="w-full text-center text-xs text-muted-foreground hover:text-white transition mt-2"
            >
              Change Mobile Number
            </button>
          </form>
        )}

        {/* Footer links */}
        <div className="mt-8 border-t border-zinc-800/80 pt-6 text-center text-xs text-muted-foreground flex flex-col gap-4">
          <Link 
            href="/auth/login"
            className="font-semibold text-primary hover:text-primary/90 transition"
          >
            Log in using Email & Password
          </Link>
        </div>

      </div>
    </div>
  );
}
