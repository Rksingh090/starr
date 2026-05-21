"use client";

import { useState, useEffect } from "react";
import { Bell, User, LogOut, Check } from "lucide-react";
import { apiRequest, clearAuth, getUserData } from "@/lib/api";
import { useRouter } from "next/navigation";
import { Notification } from "@/types";

export default function Navbar() {
  const [user, setUser] = useState<any>(null);
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [showNotifications, setShowNotifications] = useState(false);
  const [unreadCount, setUnreadCount] = useState(0);
  const router = useRouter();

  useEffect(() => {
    setUser(getUserData());
    fetchNotifications();

    // Poll for notifications every 30 seconds
    const interval = setInterval(fetchNotifications, 30000);
    return () => clearInterval(interval);
  }, []);

  const fetchNotifications = async () => {
    try {
      const data = await apiRequest<Notification[]>("/notifications/me");
      setNotifications(data || []);
      setUnreadCount(data.filter((n) => n.status !== "sent" && n.status !== "read").length);
    } catch (err) {
      // Ignore background fetch issues silently
    }
  };

  const markAsRead = async (id: string) => {
    try {
      await apiRequest(`/notifications/me/read?id=${id}`, { method: "PATCH" });
      setNotifications((prev) =>
        prev.map((n) => (n.id === id ? { ...n, status: "read" } : n))
      );
      setUnreadCount((c) => Math.max(0, c - 1));
    } catch (err) {
      // Ignore read action issues
    }
  };

  const markAllAsRead = async () => {
    try {
      await apiRequest("/notifications/me/read", { method: "PATCH" });
      setNotifications((prev) =>
        prev.map((n) => ({ ...n, status: "read" }))
      );
      setUnreadCount(0);
    } catch (err) {
      // Ignore read action issues
    }
  };

  const handleLogout = () => {
    clearAuth();
    router.push("/auth/login");
  };

  return (
    <nav className="glass sticky top-0 z-40 flex h-16 w-full items-center justify-between px-6 backdrop-blur-md">
      <div className="flex items-center gap-4">
        <h1 className="font-display text-xl font-bold tracking-tight text-white md:hidden">
          STTAR
        </h1>
        <span className="hidden font-sans text-sm text-muted-foreground md:inline-block">
          Welcome back, <span className="font-medium text-white">{user?.name || "User"}</span>
        </span>
      </div>

      <div className="flex items-center gap-4">
        {/* Notifications Popover */}
        <div className="relative">
          <button
            onClick={() => setShowNotifications(!showNotifications)}
            className="relative rounded-lg p-2 text-muted-foreground transition hover:bg-zinc-800 hover:text-white"
          >
            <Bell size={20} />
            {unreadCount > 0 && (
              <span className="absolute top-1.5 right-1.5 flex h-4 w-4 items-center justify-center rounded-full bg-primary text-[10px] font-bold text-white">
                {unreadCount}
              </span>
            )}
          </button>

          {showNotifications && (
            <div className="glass absolute right-0 mt-2 w-80 rounded-xl bg-zinc-950 p-2 shadow-2xl ring-1 ring-white/10 animate-in fade-in slide-in-from-top-3 duration-200">
              <div className="flex items-center justify-between border-b border-zinc-800 px-3 py-2">
                <span className="font-display text-xs font-semibold text-white">Notifications</span>
                <div className="flex items-center gap-2">
                  {unreadCount > 0 && (
                    <button
                      onClick={markAllAsRead}
                      className="text-[10px] text-primary hover:underline transition"
                    >
                      Mark all read
                    </button>
                  )}
                  <span className="text-[10px] text-muted-foreground">{unreadCount} unread</span>
                </div>
              </div>
              <div className="max-h-64 overflow-y-auto py-1">
                {notifications.length === 0 ? (
                  <div className="px-3 py-8 text-center text-xs text-muted-foreground">
                    No notifications yet
                  </div>
                ) : (
                  notifications.map((n) => (
                    <div
                      key={n.id}
                      className={`flex flex-col gap-1 rounded-lg px-3 py-2 transition hover:bg-zinc-900 ${
                        n.status !== "read" ? "bg-zinc-900/30" : ""
                      }`}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="text-xs font-medium text-white">{n.title}</span>
                        {n.status !== "read" && (
                          <button
                            onClick={() => markAsRead(n.id)}
                            className="rounded p-0.5 text-primary hover:bg-primary/10"
                            title="Mark as read"
                          >
                            <Check size={12} />
                          </button>
                        )}
                      </div>
                      <p className="text-[11px] leading-relaxed text-muted-foreground">{n.message}</p>
                      <span className="text-[9px] text-zinc-500">
                        {new Date(n.created_at).toLocaleDateString()}
                      </span>
                    </div>
                  ))
                )}
              </div>
            </div>
          )}
        </div>

        {/* User Card & Logout */}
        <div className="flex items-center gap-3 border-l border-zinc-800 pl-4">
          <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary/20 text-primary">
            <User size={16} />
          </div>
          <div className="hidden flex-col md:flex">
            <span className="text-xs font-medium text-white leading-none">{user?.name || "Participant"}</span>
            <span className="text-[9px] text-muted-foreground uppercase tracking-wider mt-0.5">
              {user?.roles?.join(", ") || "User"}
            </span>
          </div>
          <button
            onClick={handleLogout}
            className="rounded-lg p-2 text-muted-foreground transition hover:bg-zinc-800 hover:text-rose-400"
            title="Log out"
          >
            <LogOut size={18} />
          </button>
        </div>
      </div>
    </nav>
  );
}
