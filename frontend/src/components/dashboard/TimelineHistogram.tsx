"use client";

import { trpc } from "@/lib/trpc";
import { BarChart, Bar, XAxis, Tooltip, ResponsiveContainer } from "recharts";

export function TimelineHistogram() {
  const { data } = trpc.history.getTimeline.useQuery(undefined, {
    refetchInterval: 30000,
  });

  const buckets = data?.buckets || [];
  const total24h = buckets.reduce((acc, b) => acc + b.total, 0);

  return (
    <div className="rounded-xl border border-card-border bg-card/80 p-3.5 backdrop-blur-sm shadow-xl transition-colors duration-200">
      <div className="flex items-center justify-between mb-2">
        <div className="flex items-center space-x-3">
          <span className="text-xs font-semibold uppercase tracking-wider text-foreground">
            Activity Timeline
          </span>
          <span className="text-xs text-slate-500 dark:text-slate-400 font-mono">Last 24 Hours</span>
        </div>
        <div className="flex items-center space-x-4 text-xs">
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#ff9900]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">AWS</span>
          </div>
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#0078d4]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">Azure</span>
          </div>
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#4285f4]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">Google</span>
          </div>
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#24292f] dark:bg-[#e6edf3]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">GitHub</span>
          </div>
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#fc6d26]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">GitLab</span>
          </div>
          <div className="flex items-center space-x-1.5">
            <span className="h-2 w-2 rounded-full bg-[#f48120]"></span>
            <span className="text-slate-600 dark:text-slate-400 font-medium">Cloudflare</span>
          </div>
          <div className="border-l border-card-border pl-3 text-slate-600 dark:text-slate-400">
            Total: <span className="font-bold text-foreground font-mono">{total24h}</span>
          </div>
        </div>
      </div>

      <div className="h-14 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={buckets} margin={{ top: 2, right: 0, left: 0, bottom: 0 }}>
            <XAxis
              dataKey="label"
              stroke="#64748b"
              fontSize={10}
              tickLine={false}
              axisLine={false}
              interval={3}
            />
            <Tooltip
              content={({ active, payload }) => {
                if (active && payload && payload.length) {
                  const d = payload[0].payload;
                  return (
                    <div className="rounded-lg border border-card-border bg-card p-2 text-xs shadow-2xl text-foreground">
                      <p className="font-semibold text-foreground mb-1">{d.label} UTC</p>
                      <div className="space-y-0.5 font-mono text-[11px]">
                        {d.aws > 0 && <p className="text-[#ff9900]">AWS: {d.aws}</p>}
                        {d.azure > 0 && <p className="text-[#0078d4]">Azure: {d.azure}</p>}
                        {d.google > 0 && <p className="text-[#4285f4]">Google: {d.google}</p>}
                        {d.github > 0 && <p className="text-[#24292f] dark:text-[#e6edf3]">GitHub: {d.github}</p>}
                        {d.gitlab > 0 && <p className="text-[#fc6d26]">GitLab: {d.gitlab}</p>}
                        {d.cloudflare > 0 && <p className="text-[#f48120]">Cloudflare: {d.cloudflare}</p>}
                        <p className="border-t border-card-border pt-0.5 text-foreground font-bold">
                          Total: {d.total}
                        </p>
                      </div>
                    </div>
                  );
                }
                return null;
              }}
            />
            <Bar dataKey="aws" stackId="a" fill="#ff9900" radius={[1, 1, 0, 0]} />
            <Bar dataKey="azure" stackId="a" fill="#0078d4" radius={[1, 1, 0, 0]} />
            <Bar dataKey="google" stackId="a" fill="#4285f4" radius={[1, 1, 0, 0]} />
            <Bar dataKey="github" stackId="a" fill="#334155" radius={[1, 1, 0, 0]} />
            <Bar dataKey="gitlab" stackId="a" fill="#fc6d26" radius={[1, 1, 0, 0]} />
            <Bar dataKey="cloudflare" stackId="a" fill="#f48120" radius={[1, 1, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
