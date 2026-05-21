"use client";

import { useEffect, useState, useRef } from "react";
import { useRouter, useParams, useSearchParams } from "next/navigation";
import { ArrowLeft, PlayCircle, BookOpen, Clock, AlertTriangle, ShieldCheck } from "lucide-react";
import { apiRequest, getAccessToken, getUserData } from "@/lib/api";
import { Training } from "@/types";
import Link from "next/link";
import VideoPlayer from "@/components/video-player";

export default function CinemaWatchPage() {
  const router = useRouter();
  const { id: trainingId, recordingId } = useParams();
  const [training, setTraining] = useState<Training | null>(null);
  const [recordings, setRecordings] = useState<any[]>([]);
  const [activeRecording, setActiveRecording] = useState<any | null>(null);
  const [streamUrl, setStreamUrl] = useState<string | null>(null);
  const [initialProgress, setInitialProgress] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const user = getUserData();

  // Ref to throttle progress tracking database submissions
  const lastLoggedSecond = useRef<number>(-1);
  const isSavingLog = useRef<boolean>(false);

  useEffect(() => {
    if (!getAccessToken()) {
      router.push("/auth/login");
      return;
    }
    loadCinemaData();
  }, [recordingId]);

  const loadCinemaData = async () => {
    try {
      setLoading(true);
      setError(null);

      // Fetch training & session info
      const trainingData = await apiRequest<Training>(`/trainings/${trainingId}`);
      setTraining(trainingData);

      // Fetch recordings list
      const recordingsData = await apiRequest<any[]>(`/trainings/${trainingId}/recordings`);
      setRecordings(recordingsData);

      const activeRec = recordingsData.find((r) => r.id === recordingId);
      if (!activeRec) {
        throw new Error("Recording not found in this training session archive.");
      }
      setActiveRecording(activeRec);

      // Fetch secure range-request streaming URL
      const streamData = await apiRequest<{ stream_url: string }>(`/recordings/${recordingId}/stream`);
      setStreamUrl(streamData.stream_url);

      // Fetch playback logs progress
      const playbackData = await apiRequest<any>(`/recordings/${recordingId}/playback`).catch(() => null);
      if (playbackData && playbackData.progress_seconds) {
        setInitialProgress(playbackData.progress_seconds);
      } else {
        setInitialProgress(0);
      }

    } catch (err: any) {
      console.error(err);
      setError(err.error || err.message || "Unauthorized playback check.");
    } finally {
      setLoading(false);
    }
  };

  // Log playback progress every 6 seconds to avoid DB spamming
  const handlePlayerProgress = async (currentTime: number, duration: number) => {
    const roundedSecond = Math.floor(currentTime);
    
    // Log progress every 6 seconds
    if (roundedSecond % 6 === 0 && roundedSecond !== lastLoggedSecond.current && !isSavingLog.current) {
      lastLoggedSecond.current = roundedSecond;
      isSavingLog.current = true;
      try {
        await apiRequest(`/recordings/${recordingId}/log`, {
          method: "POST",
          body: JSON.stringify({
            progress_seconds: roundedSecond,
            duration_seconds: Math.floor(duration),
          }),
        });
      } catch (err) {
        console.error("Failed to log progress:", err);
      } finally {
        isSavingLog.current = false;
      }
    }
  };

  if (loading) {
    return (
      <div className="flex h-screen w-full items-center justify-center bg-zinc-950">
        <div className="flex flex-col items-center gap-3">
          <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
          <span className="text-xs text-zinc-400 font-mono tracking-widest uppercase">Decryption Link Active...</span>
        </div>
      </div>
    );
  }

  if (error || !activeRecording) {
    return (
      <div className="flex h-screen items-center justify-center bg-zinc-950 p-6">
        <div className="glass rounded-2xl p-8 max-w-md w-full text-center border border-red-500/20 bg-zinc-900/40">
          <AlertTriangle className="mx-auto text-amber-500 mb-4" size={40} />
          <h3 className="text-lg font-bold text-white font-display">DRM Security Verification Failed</h3>
          <p className="text-xs text-muted-foreground mt-2 leading-relaxed">
            {error || "Verification checks rejected stream connection."}
          </p>
          <Link 
            href={`/training/${trainingId}`}
            className="mt-6 inline-flex bg-zinc-800 hover:bg-zinc-700 text-white font-semibold text-xs px-5 py-2.5 rounded-xl transition duration-200"
          >
            Return to Training
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-zinc-950 text-white flex flex-col">
      {/* Header Bar */}
      <header className="h-16 border-b border-zinc-900 bg-zinc-950 px-6 flex items-center justify-between shrink-0">
        <div className="flex items-center gap-4">
          <Link 
            href={`/training/${trainingId}`}
            className="p-2 hover:bg-zinc-900 rounded-lg text-zinc-400 hover:text-white transition"
          >
            <ArrowLeft size={16} />
          </Link>
          <div className="space-y-0.5">
            <h1 className="text-sm font-bold text-white line-clamp-1">{activeRecording.title}</h1>
            <p className="text-[10px] text-zinc-400 line-clamp-1">{training?.title}</p>
          </div>
        </div>

        <div className="flex items-center gap-2 px-3 py-1 bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 rounded-lg text-[10px] font-semibold">
          <ShieldCheck size={12} />
          <span>DRM Protected</span>
        </div>
      </header>

      {/* Workspace Area */}
      <div className="flex-1 flex flex-col lg:flex-row min-h-0">
        
        {/* Main Video Arena */}
        <div className="flex-1 p-6 flex flex-col justify-center bg-black/40 lg:border-r border-zinc-900">
          <div className="max-w-5xl w-full mx-auto space-y-4">
            {streamUrl ? (
              <VideoPlayer 
                src={streamUrl}
                initialTime={initialProgress}
                userEmail={user?.email || "anonymous@sttar.in"}
                onProgress={handlePlayerProgress}
              />
            ) : (
              <div className="aspect-video bg-zinc-900 rounded-2xl flex items-center justify-center border border-zinc-800 text-sm text-zinc-400 font-mono">
                Decryption failed. Stream signature rejected.
              </div>
            )}

            {/* Video description */}
            <div className="p-4 bg-zinc-900/20 rounded-xl border border-zinc-900/60 flex justify-between items-start gap-4">
              <div className="space-y-1">
                <h3 className="text-xs font-bold text-white">Workshop Session Recording Archives</h3>
                <p className="text-[10px] text-zinc-500 leading-relaxed max-w-2xl">
                  This recording contains proprietary curriculum and teacher developmental guidelines. In accordance with security protocols, user watermarks are dynamically mapped onto this video stream. Screen records and offline downloading are explicitly disabled.
                </p>
              </div>
              <div className="shrink-0 text-right text-[10px] text-zinc-500 space-y-0.5 font-mono">
                <div>User ID: {user?.id?.substring(0, 8)}...</div>
                <div>Status: Session Enrolled</div>
              </div>
            </div>
          </div>
        </div>

        {/* Dynamic Playlist Sidebar */}
        <div className="w-full lg:w-80 border-t lg:border-t-0 border-zinc-900 bg-zinc-950 p-6 flex flex-col shrink-0 overflow-y-auto">
          <h2 className="font-display text-xs font-extrabold text-zinc-400 uppercase tracking-wider mb-4 flex items-center gap-1.5">
            <BookOpen size={14} className="text-primary" /> Recording Playlists
          </h2>

          <div className="space-y-3">
            {recordings.map((rec) => {
              const isActive = rec.id === recordingId;
              return (
                <Link
                  key={rec.id}
                  href={`/training/${trainingId}/watch/${rec.id}`}
                  className={`block rounded-xl p-3.5 border transition text-left ${
                    isActive 
                      ? "bg-primary/10 border-primary/30 text-white" 
                      : "bg-zinc-900/20 border-zinc-900 hover:border-zinc-800 text-zinc-300"
                  }`}
                >
                  <div className="flex gap-3">
                    <PlayCircle 
                      size={18} 
                      className={`shrink-0 mt-0.5 ${isActive ? "text-primary fill-primary/10 animate-pulse" : "text-zinc-500"}`} 
                    />
                    <div className="space-y-1 flex-1">
                      <h4 className={`text-[11px] font-bold leading-normal ${isActive ? "text-white" : "text-zinc-200"}`}>
                        {rec.title}
                      </h4>
                      <div className="flex items-center justify-between text-[9px] text-zinc-500 font-mono">
                        <span className="flex items-center gap-0.5">
                          <Clock size={10} /> {Math.round(rec.duration / 60)} mins
                        </span>
                        {isActive && <span className="text-primary font-bold">WATCHING</span>}
                      </div>
                    </div>
                  </div>
                </Link>
              );
            })}
          </div>
        </div>

      </div>
    </div>
  );
}
