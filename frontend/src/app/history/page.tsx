"use client";

import { useState } from "react";
import { trpc } from "@/lib/trpc";
import { Download, Search, ChevronLeft, ChevronRight, ExternalLink, CheckCircle2, AlertCircle } from "lucide-react";
import { formatTimeAgo, formatDuration } from "@/lib/utils";

export default function HistoryPage() {
  const [provider, setProvider] = useState("all");
  const [severity, setSeverity] = useState("all");
  const [status, setStatus] = useState("all");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const limit = 20;

  const { data } = trpc.history.list.useQuery({
    provider: provider === "all" ? undefined : provider,
    severity: severity === "all" ? undefined : severity,
    status: status === "all" ? undefined : status,
    limit,
    offset: (page - 1) * limit,
  });

  const incidents = data?.incidents || [];
  const total = data?.total || 0;
  const totalPages = Math.max(1, Math.ceil(total / limit));

  const filtered = incidents.filter((i) =>
    search ? (i.title + i.service + i.description).toLowerCase().includes(search.toLowerCase()) : true
  );

  const handleExportCSV = () => {
    const headers = ["ID", "Provider", "Service", "Region", "Title", "Severity", "Status", "StartedAt", "ResolvedAt", "URL"];
    const rows = filtered.map((i) => [
      i.id,
      i.provider,
      i.service,
      i.region,
      `"${i.title.replace(/"/g, '""')}"`,
      i.severity,
      i.status,
      i.started_at,
      i.resolved_at || "",
      i.source_url,
    ]);

    const csvContent = "data:text/csv;charset=utf-8," + [headers.join(","), ...rows.map((e) => e.join(","))].join("\n");
    const encodedUri = encodeURI(csvContent);
    const link = document.createElement("a");
    link.setAttribute("href", encodedUri);
    link.setAttribute("download", `racoon_incidents_${new Date().toISOString().split("T")[0]}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  return (
    <div className="mx-auto max-w-7xl space-y-6 text-foreground">
      {/* Header */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-b border-card-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-wide">Incident History</h1>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            Searchable historical record of cloud and developer service outages logged in PostgreSQL.
          </p>
        </div>
        <button
          onClick={handleExportCSV}
          disabled={filtered.length === 0}
          className="flex items-center space-x-2 rounded-xl bg-card border border-card-border px-4 py-2 text-xs font-semibold text-foreground hover:bg-card-hover transition-colors shadow-sm"
        >
          <Download className="h-4 w-4 text-orange-500" />
          <span>Export CSV</span>
        </button>
      </div>

      {/* Filters Bar */}
      <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-4 gap-3 rounded-2xl border border-card-border bg-card/80 p-4 backdrop-blur-md shadow-md">
        <div className="relative">
          <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
          <input
            type="text"
            placeholder="Search service, title..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full rounded-xl border border-card-border bg-card pl-9 pr-3 py-2 text-xs text-foreground placeholder-slate-400 focus:outline-none focus:border-orange-500 shadow-xs"
          />
        </div>

        <div>
          <select
            value={provider}
            onChange={(e) => {
              setProvider(e.target.value);
              setPage(1);
            }}
            className="w-full rounded-xl border border-card-border bg-card px-3 py-2 text-xs text-foreground focus:outline-none focus:border-orange-500 shadow-xs"
          >
            <option value="all">All Providers</option>
            <option value="aws">Amazon Web Services</option>
            <option value="azure">Microsoft Azure</option>
            <option value="google">Google Cloud</option>
            <option value="github">GitHub</option>
            <option value="gitlab">GitLab</option>
            <option value="cloudflare">Cloudflare</option>
          </select>
        </div>

        <div>
          <select
            value={severity}
            onChange={(e) => {
              setSeverity(e.target.value);
              setPage(1);
            }}
            className="w-full rounded-xl border border-card-border bg-card px-3 py-2 text-xs text-foreground focus:outline-none focus:border-orange-500 shadow-xs"
          >
            <option value="all">All Severities</option>
            <option value="critical">Critical Outage</option>
            <option value="warning">Warning / Degraded</option>
            <option value="informational">Informational</option>
          </select>
        </div>

        <div>
          <select
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setPage(1);
            }}
            className="w-full rounded-xl border border-card-border bg-card px-3 py-2 text-xs text-foreground focus:outline-none focus:border-orange-500 shadow-xs"
          >
            <option value="all">All Statuses</option>
            <option value="active">Active only</option>
            <option value="resolved">Resolved only</option>
          </select>
        </div>
      </div>

      {/* Incidents Table */}
      <div className="rounded-2xl border border-card-border bg-card backdrop-blur-md overflow-hidden shadow-xl">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-card-border bg-slate-50 dark:bg-slate-900/60 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
              <tr>
                <th className="py-3 px-4">Provider</th>
                <th className="py-3 px-4">Service & Region</th>
                <th className="py-3 px-4">Incident Title</th>
                <th className="py-3 px-4">Duration</th>
                <th className="py-3 px-4">Severity</th>
                <th className="py-3 px-4">Status</th>
                <th className="py-3 px-4 text-right">Source</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-card-border font-mono">
              {filtered.map((inc) => {
                const isResolved = Boolean(inc.resolved_at);
                const isCritical = inc.severity === "critical";
                return (
                  <tr key={inc.id} className="hover:bg-card-hover transition-colors font-sans">
                    <td className="py-3 px-4 font-mono font-bold uppercase text-[11px]">
                      <span
                        className="rounded px-2 py-0.5 font-bold"
                        style={{
                          backgroundColor: `${
                            inc.provider === "aws"
                              ? "#ff9900"
                              : inc.provider === "azure"
                              ? "#0078d4"
                              : inc.provider === "google"
                              ? "#4285f4"
                              : inc.provider === "github"
                              ? "#24292f"
                              : inc.provider === "gitlab"
                              ? "#fc6d26"
                              : "#f48120"
                          }20`,
                          color:
                            inc.provider === "aws"
                              ? "#ff9900"
                              : inc.provider === "azure"
                              ? "#0078d4"
                              : inc.provider === "google"
                              ? "#4285f4"
                              : inc.provider === "github"
                              ? "#24292f"
                              : inc.provider === "gitlab"
                              ? "#fc6d26"
                              : "#f48120",
                        }}
                      >
                        {inc.provider}
                      </span>
                    </td>
                    <td className="py-3 px-4 font-mono text-foreground">
                      <div className="font-bold">{inc.service}</div>
                      <div className="text-[10px] text-slate-500 dark:text-slate-400">{inc.region || "Global"}</div>
                    </td>
                    <td className="py-3 px-4 font-sans text-slate-600 dark:text-slate-300 max-w-sm">
                      <div className="font-semibold text-foreground line-clamp-1">{inc.title}</div>
                      <div className="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-1 mt-0.5">{inc.description}</div>
                    </td>
                    <td className="py-3 px-4 font-mono text-slate-500 dark:text-slate-400 text-[11px]">
                      <div>{formatDuration(inc.started_at, inc.resolved_at)}</div>
                      <div className="text-[10px] text-slate-400">{formatTimeAgo(inc.started_at)}</div>
                    </td>
                    <td className="py-3 px-4 font-mono text-[11px] uppercase">
                      <span
                        className={`font-bold ${
                          isCritical ? "text-red-500" : inc.severity === "warning" ? "text-amber-500" : "text-blue-500"
                        }`}
                      >
                        {inc.severity}
                      </span>
                    </td>
                    <td className="py-3 px-4">
                      {isResolved ? (
                        <span className="inline-flex items-center space-x-1 text-emerald-600 dark:text-emerald-400 text-[11px] font-medium">
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          <span>Resolved</span>
                        </span>
                      ) : (
                        <span className="inline-flex items-center space-x-1 text-red-500 text-[11px] font-bold">
                          <AlertCircle className="h-3.5 w-3.5 animate-pulse" />
                          <span className="capitalize">{inc.status}</span>
                        </span>
                      )}
                    </td>
                    <td className="py-3 px-4 text-right">
                      {inc.source_url && (
                        <a
                          href={inc.source_url}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center space-x-1 text-slate-400 hover:text-orange-500 transition-colors"
                        >
                          <ExternalLink className="h-3.5 w-3.5" />
                        </a>
                      )}
                    </td>
                  </tr>
                );
              })}

              {filtered.length === 0 && (
                <tr>
                  <td colSpan={7} className="py-12 text-center text-slate-400 font-sans">
                    No incidents match the selected filters.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {totalPages > 1 && (
          <div className="flex items-center justify-between border-t border-card-border p-4 text-xs text-slate-500 dark:text-slate-400">
            <span>
              Showing {(page - 1) * limit + 1} - {Math.min(page * limit, total)} of {total} records
            </span>
            <div className="flex items-center space-x-2">
              <button
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page <= 1}
                className="flex items-center space-x-1 rounded-lg border border-card-border px-3 py-1.5 hover:bg-card-hover disabled:opacity-30 disabled:hover:bg-transparent text-foreground"
              >
                <ChevronLeft className="h-4 w-4" />
                <span>Prev</span>
              </button>
              <span className="font-mono text-foreground font-bold">
                {page} / {totalPages}
              </span>
              <button
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                disabled={page >= totalPages}
                className="flex items-center space-x-1 rounded-lg border border-card-border px-3 py-1.5 hover:bg-card-hover disabled:opacity-30 disabled:hover:bg-transparent text-foreground"
              >
                <span>Next</span>
                <ChevronRight className="h-4 w-4" />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
