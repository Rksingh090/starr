import Sidebar from "@/components/sidebar";
import Navbar from "@/components/navbar";

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="flex h-screen w-screen overflow-hidden bg-background text-foreground">
      {/* 1. Global Navigation Sidebar */}
      <Sidebar />

      {/* 2. Primary Layout Container */}
      <div className="flex flex-1 flex-col overflow-y-auto">
        <Navbar />
        
        {/* 3. Screen Viewport */}
        <main className="flex-1 p-6 md:p-8 bg-mesh">
          <div className="mx-auto max-w-7xl">
            {children}
          </div>
        </main>
      </div>
    </div>
  );
}
