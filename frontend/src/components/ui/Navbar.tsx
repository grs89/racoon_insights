"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Activity, History, Settings, ShieldAlert, Sun, Moon } from "lucide-react";
import { trpc } from "@/lib/trpc";
import { useTheme } from "@/lib/theme-provider";
import { useEffect, useState } from "react";

export function Navbar() {
  const pathname = usePathname();
  const { theme, toggleTheme } = useTheme();
  const { data: statusData, dataUpdatedAt } = trpc.status.getAll.useQuery(undefined, {
    refetchInterval: 15000,
  });

  const [secondsAgo, setSecondsAgo] = useState(0);

  useEffect(() => {
    setSecondsAgo(0);
    const interval = setInterval(() => {
      setSecondsAgo((prev) => prev + 1);
    }, 1000);
    return () => clearInterval(interval);
  }, [dataUpdatedAt]);

  const totalActive = statusData?.all?.filter((i) => !i.resolved_at).length || 0;

  return (
    <header className="sticky top-0 z-50 border-b border-card-border bg-background/80 backdrop-blur-md transition-colors duration-200">
      <div className="mx-auto flex h-14 max-w-[1920px] items-center justify-between px-4 sm:px-6">
        {/* Brand */}
        <div className="flex items-center space-x-6">
          <Link href="/" className="flex items-center space-x-2.5 group">
            <img
              src="/logo.png"
              alt="Racoon Logo"
              className="h-8 w-8 rounded-lg object-cover ring-1 ring-cyan-500/40 shadow-sm shadow-cyan-500/20 transition-transform group-hover:scale-105"
            />
            <div className="flex flex-col">
              <span className="font-bold tracking-wider text-foreground text-base">
                RACOON
              </span>
              <span className="text-[10px] text-slate-500 dark:text-slate-400 font-mono -mt-1 tracking-widest uppercase">
                Cloud Insights
              </span>
            </div>
          </Link>

          {/* Live Indicator */}
          <div className="hidden items-center space-x-2 rounded-full border border-card-border bg-card/60 px-3 py-1 text-xs sm:flex">
            <span className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-red-400 opacity-75"></span>
              <span className="relative inline-flex h-2 w-2 rounded-full bg-red-500"></span>
            </span>
            <span className="font-semibold text-red-500 dark:text-red-400 tracking-wider">LIVE</span>
            <span className="text-slate-400 dark:text-slate-600">|</span>
            <span className="text-slate-500 dark:text-slate-400 font-mono">{secondsAgo}s ago</span>
          </div>

          {totalActive > 0 && (
            <div className="hidden lg:flex items-center space-x-1.5 rounded-full bg-red-500/10 border border-red-500/30 px-2.5 py-0.5 text-xs text-red-500 dark:text-red-400 font-medium">
              <ShieldAlert className="h-3.5 w-3.5" />
              <span>{totalActive} Active Incidents</span>
            </div>
          )}
        </div>

        {/* Navigation Links & Theme Toggle */}
        <div className="flex items-center space-x-2 sm:space-x-3">
          <nav className="flex items-center space-x-1 sm:space-x-2">
            <Link
              href="/"
              className={`flex items-center space-x-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
                pathname === "/"
                  ? "bg-card-border text-foreground shadow-sm font-semibold"
                  : "text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground"
              }`}
            >
              <Activity className="h-4 w-4" />
              <span>Dashboard</span>
            </Link>

            <Link
              href="/history"
              className={`flex items-center space-x-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
                pathname === "/history"
                  ? "bg-card-border text-foreground shadow-sm font-semibold"
                  : "text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground"
              }`}
            >
              <History className="h-4 w-4" />
              <span>History</span>
            </Link>

            <Link
              href="/settings"
              className={`flex items-center space-x-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
                pathname === "/settings"
                  ? "bg-card-border text-foreground shadow-sm font-semibold"
                  : "text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground"
              }`}
            >
              <Settings className="h-4 w-4" />
              <span>Settings</span>
            </Link>
          </nav>

          {/* Theme Toggle Button (Day / Night mode) */}
          <div className="border-l border-card-border pl-2 sm:pl-3">
            <button
              onClick={toggleTheme}
              className="flex items-center justify-center h-9 w-9 rounded-lg border border-card-border bg-card text-foreground hover:bg-card-hover transition-colors shadow-sm"
              title={theme === "dark" ? "Switch to Day Mode" : "Switch to Night Mode"}
              aria-label="Toggle theme"
            >
              {theme === "dark" ? (
                <Sun className="h-4 w-4 text-amber-400 animate-fade-in" />
              ) : (
                <Moon className="h-4 w-4 text-indigo-600 animate-fade-in" />
              )}
            </button>
          </div>
        </div>
      </div>
    </header>
  );
}
