"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { 
  LayoutDashboard, 
  GraduationCap, 
  Award, 
  Video, 
  ShieldAlert, 
  Settings, 
  Ticket, 
  Users, 
  UploadCloud 
} from "lucide-react";
import { getUserData } from "@/lib/api";

export default function Sidebar() {
  const pathname = usePathname();
  const [isAdmin, setIsAdmin] = useState(false);

  useEffect(() => {
    const user = getUserData();
    if (user && user.roles) {
      setIsAdmin(user.roles.includes("admin"));
    }
  }, [pathname]);

  const participantLinks = [
    { name: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
    { name: "Browse Trainings", href: "/training", icon: GraduationCap },
    { name: "Certificates", href: "/dashboard/certificates", icon: Award },
    { name: "Recordings & Resources", href: "/dashboard/recordings", icon: Video },
  ];

  const adminLinks = [
    { name: "Admin Panel", href: "/admin", icon: ShieldAlert },
    { name: "Manage Trainings", href: "/admin/trainings", icon: Settings },
    { name: "Manage Coupons", href: "/admin/coupons", icon: Ticket },
    { name: "Manage Users & Bulk", href: "/admin/users", icon: Users },
    { name: "Upload Video Library", href: "/admin/recordings", icon: UploadCloud },
  ];

  return (
    <aside className="glass hidden h-screen w-64 flex-col border-r border-zinc-800 p-4 md:flex">
      {/* Brand Logo Header */}
      <div className="mb-8 flex items-center gap-3 px-2 py-4">
        <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-tr from-primary to-cyan-500 shadow-lg shadow-primary/20">
          <GraduationCap className="text-white" size={22} />
        </div>
        <div className="flex flex-col">
          <span className="font-display text-lg font-bold tracking-tight text-white leading-none">STTAR</span>
          <span className="text-[10px] text-zinc-500 uppercase tracking-widest mt-1">Unified Platform</span>
        </div>
      </div>

      {/* Participant Section */}
      <div className="flex flex-col gap-2">
        <span className="px-3 text-[10px] font-bold text-zinc-500 uppercase tracking-widest">Learning Portal</span>
        <nav className="flex flex-col gap-1">
          {participantLinks.map((link) => {
            const Icon = link.icon;
            const active = pathname === link.href || pathname.startsWith(link.href + "/");
            return (
              <Link
                key={link.name}
                href={link.href}
                className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition duration-200 ${
                  active 
                    ? "bg-primary text-white text-glow shadow-lg shadow-primary/10" 
                    : "text-muted-foreground hover:bg-zinc-800/40 hover:text-white"
                }`}
              >
                <Icon size={18} />
                {link.name}
              </Link>
            );
          })}
        </nav>
      </div>

      {/* Admin Panel Section */}
      {isAdmin && (
        <div className="mt-8 flex flex-col gap-2">
          <span className="px-3 text-[10px] font-bold text-zinc-500 uppercase tracking-widest">Management</span>
          <nav className="flex flex-col gap-1">
            {adminLinks.map((link) => {
              const Icon = link.icon;
              const active = pathname === link.href || pathname.startsWith(link.href + "/");
              return (
                <Link
                  key={link.name}
                  href={link.href}
                  className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition duration-200 ${
                    active 
                      ? "bg-cyan-600 text-white shadow-lg shadow-cyan-600/10" 
                      : "text-muted-foreground hover:bg-zinc-800/40 hover:text-white"
                  }`}
                >
                  <Icon size={18} />
                  {link.name}
                </Link>
              );
            })}
          </nav>
        </div>
      )}

      {/* Decorative footer */}
      <div className="mt-auto p-2 text-center text-[10px] text-zinc-600 border-t border-zinc-800/60">
        STTAR Unified Platform v1.0
      </div>
    </aside>
  );
}
