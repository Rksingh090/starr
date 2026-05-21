"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import {
  GraduationCap,
  Award,
  Video,
  Calendar,
  ExternalLink,
  BookmarkCheck,
  ArrowUpRight
} from "lucide-react";
import { apiRequest, getAccessToken, getUserData } from "@/lib/api";
import { Enrollment, Training, TrainingSession } from "@/types";
import Link from "next/link";

export default function DashboardPage() {
  const router = useRouter();
  const [user, setUser] = useState<any>(null);
  const [enrollments, setEnrollments] = useState<Enrollment[]>([]);
  const [upcomingSessions, setUpcomingSessions] = useState<TrainingSession[]>([]);
  const [recommendations, setRecommendations] = useState<Training[]>([]);
  const [certificatesCount, setCertificatesCount] = useState(0);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Auth redirect check
    if (!getAccessToken()) {
      router.push("/auth/login");
      return;
    }

    setUser(getUserData());
    fetchDashboardData();
  }, []);

  const fetchDashboardData = async () => {
    try {
      setLoading(true);

      // 1. Fetch user's enrollments
      const enrolledData = await apiRequest<Enrollment[]>("/enrollments/me").catch(() => []);
      setEnrollments(enrolledData);

      // 2. Fetch all active trainings to extract recommendations & sessions
      const allTrainings = await apiRequest<Training[]>("/trainings").catch(() => []);

      // Recommendations: same category or upcoming, not yet enrolled
      const enrolledIDs = new Set(enrolledData.map((e) => e.training_id));
      const recommendedList = allTrainings.filter((t) => t.status === "active" && !enrolledIDs.has(t.id));
      setRecommendations(recommendedList.slice(0, 3));

      // Extract sessions from enrolled trainings
      const sessionsList: TrainingSession[] = [];
      enrolledData.forEach((e) => {
        if (e.training && e.training.sessions) {
          sessionsList.push(...e.training.sessions);
        }
      });
      // Sort upcoming sessions chronologically
      sessionsList.sort((a, b) => new Date(a.start_time).getTime() - new Date(b.start_time).getTime());
      setUpcomingSessions(sessionsList.slice(0, 4));

      // 3. Fetch certificates
      const certs = await apiRequest<any[]>("/certificates/me").catch(() => []);
      setCertificatesCount(certs.length);

    } catch (err) {
      // Handle silently or show toast
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex h-[60vh] w-full items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
      </div>
    );
  }

  // Count completions
  const completedCount = enrollments?.filter(e => e.status === "completed").length;

  return (
    <div className="space-y-8 animate-in fade-in duration-500">

      {/* 1. Dashboard Greeting Header */}
      <div className="flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
        <div>
          <h1 className="font-display text-3xl font-extrabold tracking-tight text-white">
            Participant Dashboard
          </h1>
          <p className="text-sm text-muted-foreground mt-1">
            Manage your courses, view live sessions, download certificates, and play session recordings.
          </p>
        </div>
        <Link
          href="/training"
          className="w-fit bg-primary hover:bg-primary/95 text-white font-medium text-xs px-4 py-2.5 rounded-xl transition duration-200 flex items-center gap-1.5"
        >
          Browse New Courses <ArrowUpRight size={14} />
        </Link>
      </div>

      {/* 2. Key Stats Counters */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        {[
          { label: "Enrolled Courses", val: enrollments?.length, icon: GraduationCap, color: "text-purple-400 bg-purple-500/10" },
          { label: "Completed courses", val: completedCount, icon: BookmarkCheck, color: "text-emerald-400 bg-emerald-500/10" },
          { label: "Certificates Ready", val: certificatesCount, icon: Award, color: "text-amber-400 bg-amber-500/10" },
          { label: "Live Sessions", val: upcomingSessions.length, icon: Calendar, color: "text-cyan-400 bg-cyan-500/10" }
        ].map((stat, i) => {
          const Icon = stat.icon;
          return (
            <div key={i} className="glass rounded-2xl p-5 border border-zinc-800/80">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-zinc-400">{stat.label}</span>
                <div className={`p-2 rounded-lg ${stat.color}`}>
                  <Icon size={16} />
                </div>
              </div>
              <p className="text-3xl font-display font-extrabold text-white mt-4">{stat.val}</p>
            </div>
          );
        })}
      </div>

      {/* 3. Primary Workspace Grid Layout */}
      <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">

        {/* Left Columns: Enrolled Trainings */}
        <div className="space-y-6 lg:col-span-2">
          <div className="flex items-center justify-between">
            <h2 className="font-display text-lg font-bold text-white">My Active Trainings</h2>
            <span className="text-xs text-muted-foreground">{enrollments?.length} Active</span>
          </div>

          {enrollments?.length === 0 ? (
            <div className="glass rounded-2xl p-12 text-center border border-zinc-800/80">
              <GraduationCap className="mx-auto text-zinc-600 mb-4" size={40} />
              <h3 className="text-sm font-semibold text-white">Not Enrolled in Any Course</h3>
              <p className="text-xs text-muted-foreground mt-2 max-w-sm mx-auto">
                Expand your skills by browsing and registering for premium professional educator trainings.
              </p>
              <Link
                href="/training"
                className="mt-6 inline-flex bg-zinc-800 hover:bg-zinc-700 text-white font-semibold text-xs px-4 py-2.5 rounded-xl transition duration-200"
              >
                Find a Course
              </Link>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4">
              {enrollments?.map((enrollment) => {
                const course = enrollment.training;
                if (!course) return null;
                return (
                  <div key={enrollment.id} className="glass card-glow rounded-2xl p-5 border border-zinc-800/80 flex flex-col justify-between gap-4 md:flex-row md:items-center">
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="px-2.5 py-0.5 rounded-full bg-primary/10 text-primary text-[10px] font-bold uppercase tracking-wider">
                          {course.category}
                        </span>
                        <span className="text-zinc-500 text-[10px]">
                          Enrolled: {new Date(enrollment.created_at).toLocaleDateString()}
                        </span>
                      </div>
                      <h3 className="font-display text-base font-bold text-white mt-2.5">
                        {course.title}
                      </h3>
                      <p className="text-xs text-muted-foreground mt-1">
                        Trainer: <span className="text-zinc-300 font-medium">{course.trainer_name || "Assigned Trainer"}</span>
                      </p>
                    </div>

                    <div className="flex items-center gap-3 shrink-0">
                      <Link
                        href={`/training/${course.id}`}
                        className="bg-zinc-800 hover:bg-zinc-700 text-white text-xs font-semibold px-4 py-2.5 rounded-xl transition"
                      >
                        Course details
                      </Link>
                      {enrollment.status === "completed" && (
                        <Link
                          href="/dashboard/certificates"
                          className="bg-amber-500/10 hover:bg-amber-500/20 text-amber-300 text-xs font-semibold px-4 py-2.5 rounded-xl border border-amber-500/20 transition flex items-center gap-1"
                        >
                          Certificate <Award size={14} />
                        </Link>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* Right Columns: Sidebar info */}
        <div className="space-y-8">

          {/* Upcoming Live Sessions */}
          <div className="space-y-4">
            <h2 className="font-display text-lg font-bold text-white">Upcoming Live Sessions</h2>
            <div className="flex flex-col gap-3">
              {upcomingSessions.length === 0 ? (
                <div className="glass rounded-2xl p-6 text-center text-xs text-muted-foreground border border-zinc-800/80">
                  No upcoming live classes scheduled
                </div>
              ) : (
                upcomingSessions.map((session) => (
                  <div key={session.id} className="glass rounded-xl p-4 border border-zinc-800/80 flex flex-col gap-3">
                    <div>
                      <h4 className="text-xs font-bold text-white">{session.title}</h4>
                      <p className="text-[10px] text-muted-foreground mt-1">
                        {new Date(session.start_time).toLocaleDateString()} |{" "}
                        {new Date(session.start_time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })} -{" "}
                        {new Date(session.end_time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                      </p>
                    </div>
                    {session.meet_link ? (
                      <a
                        href={session.meet_link}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="w-full bg-cyan-600/20 hover:bg-cyan-600/30 text-cyan-300 border border-cyan-500/20 text-[11px] font-semibold py-2 rounded-lg text-center flex items-center justify-center gap-1 transition"
                      >
                        Join Class <ExternalLink size={12} />
                      </a>
                    ) : (
                      <span className="text-[10px] text-zinc-500">Meeting Link Pending</span>
                    )}
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Phase 1 Promo static cards (Olympiad & Conference) */}
          <div className="space-y-4">
            <h2 className="font-display text-lg font-bold text-white">Integrated Programs</h2>
            <div className="flex flex-col gap-4">

              {/* National Teachers Olympiad Promo Card */}
              <div className="glass rounded-2xl p-5 border border-zinc-800/80 bg-gradient-to-br from-zinc-900/60 to-primary/5">
                <span className="px-2 py-0.5 rounded bg-amber-500/15 text-amber-400 text-[9px] font-extrabold uppercase tracking-widest">
                  NTO 2026
                </span>
                <h3 className="font-display text-sm font-bold text-white mt-3">
                  National Teachers Olympiad
                </h3>
                <p className="text-[11px] leading-relaxed text-muted-foreground mt-1.5">
                  National evaluation olympiad for teacher excellence. Register, take online exam, and view global rankings.
                </p>
                <a
                  href="https://nto.sttar.in"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="mt-4 inline-flex items-center gap-1 text-[11px] font-bold text-primary hover:underline"
                >
                  Register Now <ExternalLink size={12} />
                </a>
              </div>

              {/* Annual STTAR Conference Promo Card */}
              <div className="glass rounded-2xl p-5 border border-zinc-800/80 bg-gradient-to-br from-zinc-900/60 to-cyan-500/5">
                <span className="px-2 py-0.5 rounded bg-cyan-500/15 text-cyan-400 text-[9px] font-extrabold uppercase tracking-widest">
                  Annual Summit
                </span>
                <h3 className="font-display text-sm font-bold text-white mt-3">
                  STTAR International Conference
                </h3>
                <p className="text-[11px] leading-relaxed text-muted-foreground mt-1.5">
                  Participate in panel discussions, keynote sessions, and network with global education innovators.
                </p>
                <a
                  href="https://conference.sttar.in"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="mt-4 inline-flex items-center gap-1 text-[11px] font-bold text-cyan-400 hover:underline"
                >
                  Summit details <ExternalLink size={12} />
                </a>
              </div>

            </div>
          </div>

          {/* Recommendations Carousel/Grid */}
          <div className="space-y-4">
            <h2 className="font-display text-lg font-bold text-white">Recommended for You</h2>
            <div className="flex flex-col gap-3">
              {recommendations.length === 0 ? (
                <div className="glass rounded-2xl p-6 text-center text-xs text-muted-foreground border border-zinc-800/80">
                  No recommendations at the moment
                </div>
              ) : (
                recommendations.map((t) => (
                  <div key={t.id} className="glass rounded-xl p-4 border border-zinc-800/80 flex flex-col gap-2">
                    <span className="text-[9px] font-semibold text-primary uppercase">{t.category}</span>
                    <h4 className="text-xs font-bold text-white">{t.title}</h4>
                    <div className="flex items-center justify-between mt-2">
                      <span className="text-[10px] text-zinc-400 font-bold">
                        {t.price > 0 ? `₹${t.price}` : "FREE"}
                      </span>
                      <Link
                        href={`/training/${t.id}`}
                        className="text-[10px] font-bold text-cyan-400 hover:underline flex items-center gap-0.5"
                      >
                        Enroll <ArrowUpRight size={10} />
                      </Link>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>

        </div>

      </div>

    </div>
  );
}
