"use client";

import { useState } from "react";
import { ChevronLeft, ChevronRight, CheckCircle } from "lucide-react";
import type { Incident, ProviderType, ProviderSummary } from "@/types";
import { IncidentCard } from "./IncidentCard";

interface ProviderPanelProps {
  title: string;
  providers: { id: ProviderType; label: string; color: string }[];
  incidents: Record<string, Incident[]>;
  summaries: Record<string, ProviderSummary>;
  onSelectIncident?: (incident: Incident) => void;
}

export function ProviderPanel({
  title,
  providers,
  incidents,
  summaries,
  onSelectIncident,
}: ProviderPanelProps) {
  const [activeTab, setActiveTab] = useState<ProviderType>(providers[0]?.id || "aws");
  const [page, setPage] = useState(1);
  const itemsPerPage = 4;

  const currentIncidents = incidents[activeTab] || [];
  const currentSummary = summaries[activeTab];

  const totalPages = Math.max(1, Math.ceil(currentIncidents.length / itemsPerPage));
  const paginated = currentIncidents.slice((page - 1) * itemsPerPage, page * itemsPerPage);

  const handleTabChange = (prov: ProviderType) => {
    setActiveTab(prov);
    setPage(1);
  };

  return (
    <div className="flex h-full flex-col rounded-xl border border-card-border bg-card/80 p-3.5 backdrop-blur-md shadow-xl transition-colors duration-200">
      {/* Panel Header */}
      <div className="flex items-center justify-between border-b border-card-border pb-2.5 mb-3">
        <h3 className="font-bold uppercase tracking-wider text-xs text-foreground">
          {title}
        </h3>
        {currentSummary && (
          <div className="flex items-center space-x-1.5 text-xs">
            <span
              className={`h-2 w-2 rounded-full ${
                currentSummary.status === "operational"
                  ? "bg-emerald-500"
                  : currentSummary.status === "outage"
                  ? "bg-red-500 animate-pulse"
                  : "bg-amber-500"
              }`}
            />
            <span className="capitalize text-slate-500 dark:text-slate-400 font-mono text-[11px]">
              {currentSummary.status}
            </span>
          </div>
        )}
      </div>

      {/* Provider Selector Tabs */}
      <div className="flex space-x-1 mb-3 rounded-lg bg-slate-100 dark:bg-slate-900/80 p-1 border border-card-border">
        {providers.map((p) => {
          const count = (incidents[p.id] || []).filter((i) => !i.resolved_at).length;
          const isActive = activeTab === p.id;
          return (
            <button
              key={p.id}
              onClick={() => handleTabChange(p.id)}
              className={`flex flex-1 items-center justify-center space-x-1.5 rounded-md px-2 py-1 text-xs font-medium transition-all ${
                isActive
                  ? "bg-card text-foreground shadow font-bold"
                  : "text-slate-500 dark:text-slate-400 hover:text-foreground hover:bg-card-hover"
              }`}
            >
              <span
                className="h-2 w-2 rounded-full shrink-0"
                style={{ backgroundColor: p.color }}
              />
              <span className="truncate">{p.label}</span>
              {count > 0 && (
                <span className="rounded-full bg-red-500/20 text-red-500 dark:text-red-400 px-1 text-[10px] font-bold">
                  {count}
                </span>
              )}
            </button>
          );
        })}
      </div>

      {/* Incidents List */}
      <div className="flex-1 space-y-2.5 overflow-y-auto pr-1">
        {paginated.length > 0 ? (
          paginated.map((inc) => (
            <IncidentCard
              key={inc.id}
              incident={inc}
              onClick={() => onSelectIncident?.(inc)}
            />
          ))
        ) : (
          <div className="flex flex-col items-center justify-center h-48 text-center rounded-lg border border-dashed border-card-border bg-card/30 p-4">
            <CheckCircle className="h-7 w-7 text-emerald-500 dark:text-emerald-400 mb-2" />
            <p className="font-medium text-foreground text-xs">All Systems Operational</p>
            <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
              No active or recent incidents reported for {providers.find((p) => p.id === activeTab)?.label}
            </p>
          </div>
        )}
      </div>

      {/* Pagination Footer */}
      {totalPages > 1 && (
        <div className="mt-3 flex items-center justify-between border-t border-card-border pt-2.5 text-xs text-slate-500 dark:text-slate-400">
          <span>
            Page <strong className="text-foreground font-mono">{page}</strong> of {totalPages}
          </span>
          <div className="flex items-center space-x-1">
            <button
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={page <= 1}
              className="rounded p-1 text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground disabled:opacity-30 disabled:hover:bg-transparent"
            >
              <ChevronLeft className="h-4 w-4" />
            </button>
            <button
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              disabled={page >= totalPages}
              className="rounded p-1 text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground disabled:opacity-30 disabled:hover:bg-transparent"
            >
              <ChevronRight className="h-4 w-4" />
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
