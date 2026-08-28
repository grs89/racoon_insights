"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { trpc } from "@/lib/trpc";
import { TimelineHistogram } from "@/components/dashboard/TimelineHistogram";
import { WorldMap } from "@/components/dashboard/WorldMap";
import { ProviderPanel } from "@/components/dashboard/ProviderPanel";
import type { Incident, ProviderType } from "@/types";
import { ExternalLink, X, Clock, MapPin, AlertCircle } from "lucide-react";
import { formatTimeAgo, formatDuration } from "@/lib/utils";

const CLOUD_PROVIDERS: { id: ProviderType; label: string; color: string }[] = [
  { id: "aws", label: "AWS", color: "#ff9900" },
  { id: "azure", label: "Azure", color: "#0078d4" },
  { id: "google", label: "Google", color: "#4285f4" },
];

const DEV_PROVIDERS: { id: ProviderType; label: string; color: string }[] = [
  { id: "github", label: "GitHub", color: "#24292f" },
  { id: "gitlab", label: "GitLab", color: "#fc6d26" },
  { id: "cloudflare", label: "Cloudflare", color: "#f48120" },
];

export default function DashboardPage() {
  const router = useRouter();

  // Check setup status
  const { data: setupData, isLoading: isCheckingSetup } = trpc.setup.getStatus.useQuery();

  useEffect(() => {
    if (setupData?.setup_required) {
      router.push("/setup");
    }
  }, [setupData, router]);

  // Polling data
  const { data: statusData, isLoading: isLoadingStatus } = trpc.status.getAll.useQuery(undefined, {
    refetchInterval: 15000,
  });

  const [selectedIncident, setSelectedIncident] = useState<Incident | null>(null);

  if (isCheckingSetup && !setupData) {
    return (
      <div className="flex h-[80vh] items-center justify-center">
        <div className="flex flex-col items-center space-y-3">
          <div className="h-8 w-8 animate-spin rounded-full border-2 border-orange-500 border-t-transparent" />
          <span className="text-sm font-mono text-slate-500 dark:text-slate-400">Loading Cloud Insights...</span>
        </div>
      </div>
    );
  }

  const providers = statusData?.providers || {};
  const summaries = statusData?.summaries || {};
  const allIncidents = statusData?.all || [];

  return (
    <div className="mx-auto flex max-w-[1920px] flex-col space-y-4">
      {/* 1. Timeline Histogram across top (ThousandEyes header) */}
      <TimelineHistogram />

      {/* 2. Tri-column layout */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 xl:h-[calc(100vh-170px)]">
        {/* Left Column: Cloud Infrastructure (AWS, Azure, Google Cloud) */}
        <div className="lg:col-span-3 h-full min-h-[420px]">
          <ProviderPanel
            title="Cloud Infrastructure"
            providers={CLOUD_PROVIDERS}
            incidents={providers}
            summaries={summaries}
            onSelectIncident={setSelectedIncident}
          />
        </div>

        {/* Center: World Map */}
        <div className="lg:col-span-6 h-full min-h-[480px]">
          <WorldMap
            incidents={allIncidents}
            onSelectIncident={setSelectedIncident}
          />
        </div>

        {/* Right Column: Dev Tools & Edge (GitHub, GitLab, Cloudflare) */}
        <div className="lg:col-span-3 h-full min-h-[420px]">
          <ProviderPanel
            title="Dev Tools & Edge"
            providers={DEV_PROVIDERS}
            incidents={providers}
            summaries={summaries}
            onSelectIncident={setSelectedIncident}
          />
        </div>
      </div>

      {/* Incident Detail Modal */}
      {selectedIncident && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 dark:bg-black/80 p-4 backdrop-blur-sm animate-fade-in">
          <div className="relative w-full max-w-lg rounded-2xl border border-card-border bg-card p-6 shadow-2xl text-foreground">
            <button
              onClick={() => setSelectedIncident(null)}
              className="absolute right-4 top-4 rounded-lg p-1.5 text-slate-400 hover:bg-card-hover hover:text-foreground transition-colors"
            >
              <X className="h-5 w-5" />
            </button>

            <div className="flex items-center space-x-2.5 mb-4">
              <span
                className="font-bold uppercase tracking-wider text-xs px-2.5 py-1 rounded"
                style={{
                  backgroundColor: `${selectedIncident.provider === "aws" ? "#ff9900" : selectedIncident.provider === "azure" ? "#0078d4" : "#4285f4"}25`,
                  color: selectedIncident.provider === "aws" ? "#ff9900" : selectedIncident.provider === "azure" ? "#0078d4" : "#4285f4",
                }}
              >
                {selectedIncident.provider}
              </span>
              <span className="text-xs text-slate-500 dark:text-slate-400 font-mono">
                {selectedIncident.region || "Global Region"}
              </span>
            </div>

            <h2 className="text-lg font-bold text-foreground mb-2 leading-snug">
              {selectedIncident.title}
            </h2>

            <div className="my-4 rounded-xl border border-card-border bg-slate-50 dark:bg-slate-900/60 p-3.5 space-y-2 text-xs">
              <div className="flex items-center justify-between">
                <span className="flex items-center space-x-1.5 text-slate-500 dark:text-slate-400">
                  <Clock className="h-3.5 w-3.5 text-orange-500" />
                  <span>Duration:</span>
                </span>
                <span className="font-mono font-bold text-foreground">
                  {formatDuration(selectedIncident.started_at, selectedIncident.resolved_at)} ({formatTimeAgo(selectedIncident.started_at)})
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="flex items-center space-x-1.5 text-slate-500 dark:text-slate-400">
                  <AlertCircle className="h-3.5 w-3.5 text-red-500" />
                  <span>Severity:</span>
                </span>
                <span className="font-mono uppercase font-bold text-amber-500">
                  {selectedIncident.severity}
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="flex items-center space-x-1.5 text-slate-500 dark:text-slate-400">
                  <MapPin className="h-3.5 w-3.5 text-blue-500" />
                  <span>Coordinates:</span>
                </span>
                <span className="font-mono text-slate-600 dark:text-slate-300">
                  {selectedIncident.lat.toFixed(4)}, {selectedIncident.lon.toFixed(4)}
                </span>
              </div>
            </div>

            <div className="space-y-1 text-xs leading-relaxed mb-6">
              <p className="font-semibold text-foreground">Details:</p>
              <p className="rounded-lg bg-slate-100 dark:bg-slate-900/40 p-3 border border-card-border font-mono text-[11px] text-slate-700 dark:text-slate-300 max-h-40 overflow-y-auto">
                {selectedIncident.description || "No further details reported."}
              </p>
            </div>

            {selectedIncident.source_url && (
              <a
                href={selectedIncident.source_url}
                target="_blank"
                rel="noreferrer"
                className="flex items-center justify-center space-x-2 w-full rounded-xl bg-orange-500 py-2.5 text-xs font-bold text-white hover:bg-orange-600 shadow-lg shadow-orange-500/20 transition-colors"
              >
                <span>View on Official Status Dashboard</span>
                <ExternalLink className="h-3.5 w-3.5" />
              </a>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
