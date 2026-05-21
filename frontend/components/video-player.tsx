"use client";

import { useEffect, useRef, useState } from "react";
import { Play, Pause, Volume2, VolumeX, Maximize, RotateCcw } from "lucide-react";

interface VideoPlayerProps {
  src: string;
  initialTime?: number;
  userEmail: string;
  onProgress?: (currentTime: number, duration: number) => void;
}

export default function VideoPlayer({ src, initialTime = 0, userEmail, onProgress }: VideoPlayerProps) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [volume, setVolume] = useState(1);
  const [isMuted, setIsMuted] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [watermarkPos, setWatermarkPos] = useState({ top: "20%", left: "20%" });

  // Floating Watermark Animation
  useEffect(() => {
    const interval = setInterval(() => {
      const randomTop = Math.floor(Math.random() * 70) + 15; // 15% to 85%
      const randomLeft = Math.floor(Math.random() * 70) + 15; // 15% to 85%
      setWatermarkPos({ top: `${randomTop}%`, left: `${randomLeft}%` });
    }, 8000); // Shift watermark position every 8 seconds

    return () => clearInterval(interval);
  }, []);

  // Resume Playback on Metadata Load
  const handleLoadedMetadata = () => {
    if (videoRef.current) {
      setDuration(videoRef.current.duration);
      if (initialTime > 0 && initialTime < videoRef.current.duration) {
        videoRef.current.currentTime = initialTime;
      }
    }
  };

  // Play / Pause toggler
  const togglePlay = () => {
    if (!videoRef.current) return;
    if (isPlaying) {
      videoRef.current.pause();
    } else {
      videoRef.current.play().catch((err) => console.log("Play interrupted:", err));
    }
    setIsPlaying(!isPlaying);
  };

  // Time Updates & Progress logs
  const handleTimeUpdate = () => {
    if (!videoRef.current) return;
    const time = videoRef.current.currentTime;
    setCurrentTime(time);
    
    if (onProgress && videoRef.current.duration) {
      onProgress(time, videoRef.current.duration);
    }
  };

  // Skip progress click
  const handleSeek = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!videoRef.current) return;
    const seekTime = parseFloat(e.target.value);
    videoRef.current.currentTime = seekTime;
    setCurrentTime(seekTime);
  };

  // Mute / Unmute
  const toggleMute = () => {
    if (!videoRef.current) return;
    const nextMuted = !isMuted;
    videoRef.current.muted = nextMuted;
    setIsMuted(nextMuted);
  };

  // Volume slider change
  const handleVolumeChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!videoRef.current) return;
    const vol = parseFloat(e.target.value);
    videoRef.current.volume = vol;
    setVolume(vol);
    setIsMuted(vol === 0);
  };

  // Fullscreen Toggler
  const toggleFullscreen = () => {
    if (!containerRef.current) return;
    if (!isFullscreen) {
      if (containerRef.current.requestFullscreen) {
        containerRef.current.requestFullscreen();
      }
    } else {
      if (document.exitFullscreen) {
        document.exitFullscreen();
      }
    }
  };

  useEffect(() => {
    const handleFullscreenChange = () => {
      setIsFullscreen(!!document.fullscreenElement);
    };
    document.addEventListener("fullscreenchange", handleFullscreenChange);
    return () => document.removeEventListener("fullscreenchange", handleFullscreenChange);
  }, []);

  const formatTime = (seconds: number) => {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = Math.floor(seconds % 60);
    return [
      h > 0 ? h : null,
      m.toString().padStart(2, "0"),
      s.toString().padStart(2, "0")
    ].filter(Boolean).join(":");
  };

  return (
    <div 
      ref={containerRef}
      className="relative w-full aspect-video bg-black rounded-2xl overflow-hidden group select-none border border-zinc-800 shadow-2xl"
      onContextMenu={(e) => e.preventDefault()}
    >
      {/* Video Element */}
      <video
        ref={videoRef}
        src={src}
        className="w-full h-full object-contain cursor-pointer"
        onPlay={() => setIsPlaying(true)}
        onPause={() => setIsPlaying(false)}
        onTimeUpdate={handleTimeUpdate}
        onLoadedMetadata={handleLoadedMetadata}
        onClick={togglePlay}
        controlsList="nodownload"
        disablePictureInPicture
        playsInline
      />

      {/* Dynamic Floating DRM Watermark Overlay */}
      <div 
        className="absolute pointer-events-none text-white/10 text-[10px] md:text-xs font-mono font-bold select-none whitespace-nowrap drop-shadow-[0_2px_2px_rgba(0,0,0,0.8)] tracking-widest uppercase transition-all duration-1000 ease-in-out"
        style={{
          top: watermarkPos.top,
          left: watermarkPos.left,
        }}
      >
        {userEmail} • STTAR DRM SECURE SYSTEM
      </div>

      {/* Big Play overlay when paused */}
      {!isPlaying && (
        <div 
          onClick={togglePlay}
          className="absolute inset-0 bg-black/40 flex items-center justify-center cursor-pointer transition duration-300"
        >
          <div className="p-5 rounded-full bg-primary/80 hover:bg-primary text-white scale-90 hover:scale-100 transition duration-200 shadow-lg shadow-primary/20">
            <Play size={28} className="fill-white translate-x-0.5" />
          </div>
        </div>
      )}

      {/* Custom Control Overlay (visible on hover) */}
      <div className="absolute bottom-0 inset-x-0 bg-gradient-to-t from-black/90 via-black/40 to-transparent p-4 flex flex-col gap-3 transition-opacity duration-300 opacity-0 group-hover:opacity-100">
        
        {/* Timeline Slider */}
        <div className="flex items-center gap-3">
          <input
            type="range"
            min={0}
            max={duration || 100}
            value={currentTime}
            onChange={handleSeek}
            className="w-full h-1.5 bg-zinc-700/60 rounded-lg appearance-none cursor-pointer accent-primary hover:h-2 transition-all duration-150"
          />
        </div>

        {/* Action Controls */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-4">
            <button 
              onClick={togglePlay}
              className="text-white hover:text-primary transition"
            >
              {isPlaying ? <Pause size={18} /> : <Play size={18} className="fill-white" />}
            </button>

            <button
              onClick={() => {
                if (videoRef.current) videoRef.current.currentTime = Math.max(0, currentTime - 10);
              }}
              className="text-zinc-400 hover:text-white transition"
              title="Rewind 10s"
            >
              <RotateCcw size={16} />
            </button>

            {/* Time Display */}
            <span className="text-[11px] font-mono text-zinc-300">
              {formatTime(currentTime)} / {formatTime(duration)}
            </span>
          </div>

          <div className="flex items-center gap-4">
            {/* Volume Control */}
            <div className="flex items-center gap-2">
              <button 
                onClick={toggleMute}
                className="text-white hover:text-primary transition"
              >
                {isMuted ? <VolumeX size={18} /> : <Volume2 size={18} />}
              </button>
              <input
                type="range"
                min={0}
                max={1}
                step={0.05}
                value={isMuted ? 0 : volume}
                onChange={handleVolumeChange}
                className="w-16 h-1 bg-zinc-700 rounded-lg appearance-none cursor-pointer accent-white"
              />
            </div>

            <button 
              onClick={toggleFullscreen}
              className="text-white hover:text-primary transition"
            >
              <Maximize size={18} />
            </button>
          </div>
        </div>

      </div>
    </div>
  );
}
