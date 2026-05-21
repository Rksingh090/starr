"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { LogIn, Mail, Lock, AlertCircle, ArrowRight } from "lucide-react";
import { apiRequest, setAccessToken, setRefreshToken, setUserData } from "@/lib/api";

export default function LoginPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const isExpired = searchParams.get("expired") === "true";

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const data = await apiRequest<{
        tokens: { access_token: string; refresh_token: string };
        user: any;
      }>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });

      setAccessToken(data.tokens.access_token);
      setRefreshToken(data.tokens.refresh_token);
      setUserData(data.user);

      // Route based on roles
      if (data.user.roles.includes("admin")) {
        router.push("/admin");
      } else {
        router.push("/dashboard");
      }
    } catch (err: any) {
      setError(err.error || "Invalid email or password credentials");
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
            <LogIn className="text-white" size={24} />
          </div>
          <h2 className="font-display text-2xl font-bold tracking-tight text-white">
            Welcome back to STTAR
          </h2>
          <p className="text-xs text-muted-foreground mt-2">
            Centralized Web-based Learning Management Ecosystem
          </p>
        </div>

        {/* Warning messages */}
        {isExpired && (
          <div className="mb-6 flex items-center gap-3 rounded-xl border border-amber-500/20 bg-amber-500/10 p-3.5 text-xs text-amber-300">
            <AlertCircle size={16} className="shrink-0" />
            <span>Your session has expired. Please log in again to continue.</span>
          </div>
        )}

        {error && (
          <div className="mb-6 flex items-center gap-3 rounded-xl border border-rose-500/20 bg-rose-500/10 p-3.5 text-xs text-rose-300 animate-shake">
            <AlertCircle size={16} className="shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {/* Login form */}
        <form onSubmit={handleLogin} className="space-y-5">
          <div>
            <label className="block text-xs font-semibold text-zinc-400 mb-2">Email Address</label>
            <div className="relative">
              <Mail className="absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" size={18} />
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="you@example.com"
                className="w-full bg-zinc-900/50 border border-zinc-800 rounded-xl py-3 pl-11 pr-4 text-sm text-white placeholder-zinc-500 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 transition duration-200"
              />
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <label className="block text-xs font-semibold text-zinc-400">Password</label>
            </div>
            <div className="relative">
              <Lock className="absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" size={18} />
              <input
                type="password"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                className="w-full bg-zinc-900/50 border border-zinc-800 rounded-xl py-3 pl-11 pr-4 text-sm text-white placeholder-zinc-500 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 transition duration-200"
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-primary hover:bg-primary/95 text-white font-medium text-sm py-3 rounded-xl transition duration-200 flex items-center justify-center gap-2 hover:shadow-lg hover:shadow-primary/20 disabled:opacity-50"
          >
            {loading ? "Logging in..." : "Log In"}
            {!loading && <ArrowRight size={16} />}
          </button>
        </form>

        {/* Option toggles */}
        <div className="mt-8 border-t border-zinc-800/80 pt-6 flex flex-col gap-4 text-center">
          <Link 
            href="/auth/otp"
            className="text-xs font-semibold text-cyan-400 hover:text-cyan-300 transition"
          >
            Log in using Mobile OTP
          </Link>
          <div className="text-xs text-muted-foreground">
            Don't have an account?{" "}
            <Link 
              href="/auth/register"
              className="font-semibold text-primary hover:text-primary/90 transition"
            >
              Sign Up
            </Link>
          </div>
        </div>

      </div>
    </div>
  );
}
