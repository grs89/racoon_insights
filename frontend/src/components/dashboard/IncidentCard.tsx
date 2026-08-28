"use client";

import { ExternalLink, AlertTriangle, AlertCircle, CheckCircle2 } from "lucide-react";
import type { Incident } from "@/types";
import { formatTimeAgo, formatDuration } from "@/lib/utils";

interface IncidentCardProps {
  incident: Incident;
  onClick?: () => void;
}

const PROVIDER_NAMES: Record<string, string> = {
  aws: "Amazon Web Services",
  azure: "Microsoft Azure",
  google: "Google Cloud",
  github: "GitHub",
  gitlab: "GitLab",
  cloudflare: "Cloudflare",
};

const PROVIDER_COLORS: Record<string, string> = {
  aws: "#ff9900",
  azure: "#0078d4",
  google: "#4285f4",
  github: "#24292f",
  gitlab: "#fc6d26",
  cloudflare: "#f48120",
};

export function IncidentCard({ incident, onClick }: IncidentCardProps) {
  const isCritical = incident.severity === "critical";
  const isResolved = Boolean(incident.resolved_at);

  const brandColor = PROVIDER_COLORS[incident.provider] || "#3b82f6";

  return (
    <div
      onClick={onClick}
      className={`group relative flex flex-col rounded-xl border bg-card/90 p-3.5 transition-all duration-200 hover:bg-card-hover shadow-sm hover:shadow-md cursor-pointer ${
        isCritical
          ? "border-red-500/50 hover:border-red-500"
          : isResolved
          ? "border-card-border opacity-75"
          : "border-card-border"
      }`}
    >
      {/* Top Header: Duration & Time Ago */}
      <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400 font-mono mb-2">
        <div className="flex items-center space-x-1.5">
          <span className="font-semibold text-foreground">
            {formatDuration(incident.started_at, incident.resolved_at)} long
          </span>
        </div>
        <span>{formatTimeAgo(incident.started_at)}</span>
      </div>

      {/* Mini Sparkline Bar / Waveform */}
      <div className="mb-2.5 flex h-2 w-full items-center gap-0.5 overflow-hidden rounded bg-slate-200 dark:bg-slate-900/60 p-0.5">
        <div
          className={`h-full rounded-sm ${
            isCritical
              ? "bg-red-500 animate-pulse"
              : isResolved
              ? "bg-emerald-500"
              : "bg-amber-500"
          }`}
          style={{ width: "65%" }}
        />
        <div
          className="h-full rounded-sm opacity-40"
          style={{
            width: "35%",
            backgroundColor: brandColor,
          }}
        />
      </div>

      {/* Body: Provider Icon, Service & Title */}
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-start space-x-2.5">
          {/* Provider Dot Indicator */}
          <div
            className="mt-1 h-3 w-3 shrink-0 rounded-full shadow-xs"
            style={{ backgroundColor: brandColor }}
            title={PROVIDER_NAMES[incident.provider] || incident.provider}
          />
          <div>
            <div className="flex items-center space-x-2">
              <span className="font-bold text-foreground text-sm group-hover:text-amber-500 dark:group-hover:text-amber-400 transition-colors">
                {incident.service || PROVIDER_NAMES[incident.provider]}
              </span>
              <span className="text-[10px] text-slate-500 dark:text-slate-400 font-mono rounded bg-card-border px-1.5 py-0.5">
                {incident.region || "Global"}
              </span>
            </div>
            <p className="mt-0.5 text-xs text-slate-600 dark:text-slate-300 line-clamp-2 leading-relaxed">
              {incident.title}
            </p>
          </div>
        </div>

        {incident.source_url && (
          <a
            href={incident.source_url}
            target="_blank"
            rel="noreferrer"
            onClick={(e) => e.stopPropagation()}
            className="rounded p-1 text-slate-400 hover:bg-card-hover hover:text-foreground transition-colors"
            title="Open official status page"
          >
            <ExternalLink className="h-3.5 w-3.5" />
          </a>
        )}
      </div>

      {/* Footer Status Badge */}
      <div className="mt-2.5 flex items-center justify-between border-t border-card-border pt-2 text-[11px]">
        <div className="flex items-center space-x-1.5">
          {isResolved ? (
            <CheckCircle2 className="h-3.5 w-3.5 text-emerald-500 dark:text-emerald-400" />
          ) : isCritical ? (
            <AlertCircle className="h-3.5 w-3.5 text-red-500 dark:text-red-400 animate-pulse" />
          ) : (
            <AlertTriangle className="h-3.5 w-3.5 text-amber-500 dark:text-amber-400" />
          )}
          <span
            className={`font-medium capitalize ${
              isResolved
                ? "text-emerald-600 dark:text-emerald-400"
                : isCritical
                ? "text-red-600 dark:text-red-400"
                : "text-amber-600 dark:text-amber-400"
            }`}
          >
            {incident.status}
          </span>
        </div>
        <span className="text-slate-500 dark:text-slate-400 text-[10px] font-mono uppercase">
          {incident.severity}
        </span>
      </div>
    </div>
  );
}
