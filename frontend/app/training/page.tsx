"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { 
  Search, 
  Calendar, 
  User, 
  BookOpen, 
  ArrowRight, 
  CheckCircle,
  Tag,
  GraduationCap
} from "lucide-react";
import { apiRequest, getAccessToken } from "@/lib/api";
import { Training, Enrollment } from "@/types";
import Link from "next/link";

export default function TrainingsPage() {
  const router = useRouter();
  const [trainings, setTrainings] = useState<Training[]>([]);
  const [enrolledIds, setEnrolledIds] = useState<Set<string>>(new Set());
  const [search, setSearch] = useState("");
  const [selectedCategory, setSelectedCategory] = useState("All");
  const [loading, setLoading] = useState(true);

  // Categories list
  const categories = ["All", "Pedagogy", "Technology", "Leadership", "Life Skills", "Subject Specific"];

  useEffect(() => {
    if (!getAccessToken()) {
      router.push("/auth/login");
      return;
    }
    fetchTrainingsAndEnrollments();
  }, []);

  const fetchTrainingsAndEnrollments = async () => {
    try {
      setLoading(true);
      // Fetch both list of trainings and user's enrollments concurrently
      const [trainingsList, enrollmentsList] = await Promise.all([
        apiRequest<Training[]>("/trainings").catch(() => []),
        apiRequest<Enrollment[]>("/enrollments/me").catch(() => []),
      ]);

      setTrainings(trainingsList);
      
      const enrolledSet = new Set(enrollmentsList.map(e => e.training_id));
      setEnrolledIds(enrolledSet);
    } catch (err) {
      console.error("Failed to load trainings page data", err);
    } finally {
      setLoading(false);
    }
  };

  // Filter trainings based on search query and category
  const filteredTrainings = trainings.filter(t => {
    const matchesSearch = t.title.toLowerCase().includes(search.toLowerCase()) || 
                          (t.description && t.description.toLowerCase().includes(search.toLowerCase())) ||
                          (t.trainer_name && t.trainer_name.toLowerCase().includes(search.toLowerCase()));
    const matchesCategory = selectedCategory === "All" || t.category.toLowerCase() === selectedCategory.toLowerCase();
    return matchesSearch && matchesCategory;
  });

  const getCategoryColor = (cat: string) => {
    switch (cat.toLowerCase()) {
      case "pedagogy":
        return "from-purple-500/20 to-purple-500/5 text-purple-400 border-purple-500/20";
      case "technology":
        return "from-cyan-500/20 to-cyan-500/5 text-cyan-400 border-cyan-500/20";
      case "leadership":
        return "from-amber-500/20 to-amber-500/5 text-amber-400 border-amber-500/20";
      case "life skills":
        return "from-emerald-500/20 to-emerald-500/5 text-emerald-400 border-emerald-500/20";
      default:
        return "from-primary/20 to-primary/5 text-primary border-primary/20";
    }
  };

  if (loading) {
    return (
      <div className="flex h-[60vh] w-full items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
      </div>
    );
  }

  return (
    <div className="space-y-8 animate-in fade-in duration-500">
      
      {/* 1. Header Grid */}
      <div className="flex flex-col gap-2">
        <h1 className="font-display text-3xl font-extrabold tracking-tight text-white flex items-center gap-2.5">
          <GraduationCap className="text-primary" size={32} />
          Professional Educator Trainings
        </h1>
        <p className="text-sm text-muted-foreground mt-1 max-w-2xl">
          Advance your pedagogical expertise and digital skills with STTAR's premium, outcome-based certification modules.
        </p>
      </div>

      {/* 2. Controls Area (Search & Category Chips) */}
      <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between bg-zinc-950/40 p-4 rounded-2xl border border-zinc-800/80 glass">
        
        {/* Search Input */}
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" size={16} />
          <input 
            type="text"
            placeholder="Search trainings, topics, or instructors..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full bg-zinc-900/50 hover:bg-zinc-900 border border-zinc-800 rounded-xl py-2 pl-10 pr-4 text-xs text-white placeholder-zinc-500 focus:outline-none focus:border-primary transition"
          />
        </div>

        {/* Category Filter Chips */}
        <div className="flex flex-wrap gap-2 overflow-x-auto pb-1 md:pb-0">
          {categories.map((cat) => (
            <button
              key={cat}
              onClick={() => setSelectedCategory(cat)}
              className={`px-3.5 py-1.5 rounded-xl text-xs font-semibold border transition duration-200 cursor-pointer shrink-0 ${
                (selectedCategory === cat)
                  ? "bg-primary border-primary text-white shadow-lg shadow-primary/10"
                  : "bg-zinc-900/40 border-zinc-800 text-zinc-400 hover:border-zinc-700 hover:text-white"
              }`}
            >
              {cat}
            </button>
          ))}
        </div>

      </div>

      {/* 3. Training Cards Grid */}
      {filteredTrainings.length === 0 ? (
        <div className="glass rounded-2xl py-20 text-center border border-zinc-800/80">
          <BookOpen className="mx-auto text-zinc-600 mb-4" size={44} />
          <h3 className="text-base font-bold text-white">No Trainings Found</h3>
          <p className="text-xs text-muted-foreground mt-2 max-w-md mx-auto">
            Try adjusting your search criteria or select another filter category to discover available courses.
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {filteredTrainings.map((t) => {
            const enrolled = enrolledIds.has(t.id);
            const catStyle = getCategoryColor(t.category);
            
            return (
              <div 
                key={t.id}
                className="glass card-glow rounded-2xl border border-zinc-800/80 flex flex-col justify-between overflow-hidden bg-zinc-950/10 hover:border-zinc-700/60 transition duration-300"
              >
                {/* Header Segment with category background gradient */}
                <div className={`p-5 border-b border-zinc-800/60 bg-gradient-to-br ${catStyle}`}>
                  <div className="flex items-center justify-between gap-2">
                    <span className="px-2.5 py-0.5 rounded-full border bg-zinc-950/80 text-[10px] font-extrabold uppercase tracking-wider">
                      {t.category}
                    </span>
                    {enrolled && (
                      <span className="flex items-center gap-1.5 text-xs font-semibold text-emerald-400">
                        <CheckCircle size={14} /> Enrolled
                      </span>
                    )}
                  </div>
                  <h3 className="font-display text-lg font-bold text-white tracking-tight mt-4 line-clamp-2 min-h-[3.5rem]">
                    {t.title}
                  </h3>
                </div>

                {/* Body Details */}
                <div className="p-5 flex-1 flex flex-col justify-between gap-5">
                  <p className="text-xs text-muted-foreground line-clamp-3 leading-relaxed">
                    {t.description || "No description provided for this professional training program."}
                  </p>

                  <div className="space-y-2.5">
                    <div className="flex items-center gap-2 text-xs text-zinc-400">
                      <User size={14} className="text-zinc-500" />
                      <span>Trainer: <span className="text-zinc-200 font-semibold">{t.trainer_name || "STTAR Certified Faculty"}</span></span>
                    </div>

                    <div className="flex items-center gap-2 text-xs text-zinc-400">
                      <Calendar size={14} className="text-zinc-500" />
                      <span>
                        {new Date(t.start_date).toLocaleDateString([], { month: "short", day: "numeric" })} - {new Date(t.end_date).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
                      </span>
                    </div>
                  </div>
                </div>

                {/* Footer Section */}
                <div className="px-5 pb-5 pt-3 border-t border-zinc-800/40 flex items-center justify-between bg-zinc-950/20">
                  <div className="flex flex-col">
                    <span className="text-[10px] text-zinc-500 uppercase font-semibold">Course Fee</span>
                    <span className="text-base font-extrabold text-white flex items-center gap-1 mt-0.5">
                      <Tag size={14} className="text-primary" />
                      {t.price > 0 ? `₹${t.price.toLocaleString("en-IN")}` : "FREE"}
                    </span>
                  </div>

                  <Link 
                    href={`/training/${t.id}`}
                    className={`text-xs font-bold px-4 py-2 rounded-xl transition duration-200 flex items-center gap-1.5 ${
                      enrolled 
                        ? "bg-zinc-800 hover:bg-zinc-700 text-white" 
                        : "bg-primary hover:bg-primary/95 text-white"
                    }`}
                  >
                    {enrolled ? "Go to Course" : "Enroll Now"} <ArrowRight size={12} />
                  </Link>
                </div>

              </div>
            );
          })}
        </div>
      )}

    </div>
  );
}
