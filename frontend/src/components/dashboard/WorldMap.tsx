"use client";

import { useState } from "react";
import {
  ComposableMap,
  Geographies,
  Geography,
  Marker,
  ZoomableGroup,
} from "react-simple-maps";
import { Plus, Minus, RotateCcw, ShieldCheck } from "lucide-react";
import type { Incident } from "@/types";
import { formatTimeAgo, formatDuration } from "@/lib/utils";
import { useTheme } from "@/lib/theme-provider";

// TopoJSON world atlas
const geoUrl = "https://cdn.jsdelivr.net/npm/world-atlas@2/countries-110m.json";

interface WorldMapProps {
  incidents: Incident[];
  onSelectIncident?: (incident: Incident) => void;
}

const PROVIDER_COLORS: Record<string, { main: string; glow: string; ring: string }> = {
  aws: { main: "#ff9900", glow: "rgba(255, 153, 0, 0.6)", ring: "rgba(255, 153, 0, 0.25)" },
  azure: { main: "#0078d4", glow: "rgba(0, 120, 212, 0.6)", ring: "rgba(0, 120, 212, 0.25)" },
  google: { main: "#4285f4", glow: "rgba(66, 133, 244, 0.6)", ring: "rgba(66, 133, 244, 0.25)" },
  github: { main: "#24292f", glow: "rgba(36, 41, 47, 0.6)", ring: "rgba(36, 41, 47, 0.25)" },
  gitlab: { main: "#fc6d26", glow: "rgba(252, 109, 38, 0.6)", ring: "rgba(252, 109, 38, 0.25)" },
  cloudflare: { main: "#f48120", glow: "rgba(244, 129, 32, 0.6)", ring: "rgba(244, 129, 32, 0.25)" },
};

export function WorldMap({ incidents, onSelectIncident }: WorldMapProps) {
  const { theme } = useTheme();
  const [position, setPosition] = useState<{ coordinates: [number, number]; zoom: number }>({
    coordinates: [0, 20],
    zoom: 1,
  });
  const [hoveredIncident, setHoveredIncident] = useState<Incident | null>(null);
  const [tooltipPos, setTooltipPos] = useState<{ x: number; y: number } | null>(null);

  const handleZoomIn = () => {
    if (position.zoom >= 4) return;
    setPosition((pos) => ({ ...pos, zoom: pos.zoom * 1.5 }));
  };

  const handleZoomOut = () => {
    if (position.zoom <= 1) return;
    setPosition((pos) => ({ ...pos, zoom: pos.zoom / 1.5 }));
  };

  const handleReset = () => {
    setPosition({ coordinates: [0, 20], zoom: 1 });
  };

  // Group active incidents by coordinates
  const activeIncidents = incidents.filter((i) => !i.resolved_at);

  const isDark = theme === "dark";

  return (
    <div className="relative h-full min-h-[480px] w-full overflow-hidden rounded-xl border border-card-border bg-[#f8fafc] dark:bg-[#0a0c14] shadow-2xl transition-colors duration-200">
      {/* Map Controls */}
      <div className="absolute right-4 top-4 z-20 flex flex-col space-y-1.5 rounded-lg border border-card-border bg-card/90 p-1 backdrop-blur-md shadow-md">
        <button
          onClick={handleReset}
          className="rounded p-1.5 text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground transition-colors"
          title="Reset View"
        >
          <RotateCcw className="h-4 w-4" />
        </button>
        <button
          onClick={handleZoomIn}
          className="rounded p-1.5 text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground transition-colors"
          title="Zoom In"
        >
          <Plus className="h-4 w-4" />
        </button>
        <button
          onClick={handleZoomOut}
          className="rounded p-1.5 text-slate-500 dark:text-slate-400 hover:bg-card-hover hover:text-foreground transition-colors"
          title="Zoom Out"
        >
          <Minus className="h-4 w-4" />
        </button>
      </div>

      {/* Map Legend */}
      <div className="absolute bottom-4 left-4 z-20 flex flex-wrap items-center gap-3 rounded-lg border border-card-border bg-card/90 px-3.5 py-2 text-xs backdrop-blur-md shadow-md">
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#ff9900]"></span>
          <span className="text-foreground font-medium">AWS</span>
        </div>
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#0078d4]"></span>
          <span className="text-foreground font-medium">Azure</span>
        </div>
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#4285f4]"></span>
          <span className="text-foreground font-medium">Google</span>
        </div>
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#24292f] dark:bg-[#e6edf3]"></span>
          <span className="text-foreground font-medium">GitHub</span>
        </div>
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#fc6d26]"></span>
          <span className="text-foreground font-medium">GitLab</span>
        </div>
        <div className="flex items-center space-x-1.5">
          <span className="h-2.5 w-2.5 rounded-full bg-[#f48120]"></span>
          <span className="text-foreground font-medium">Cloudflare</span>
        </div>
        <span className="text-slate-400 dark:text-slate-600">|</span>
        <div className="flex items-center space-x-1.5">
          <span className="relative flex h-2.5 w-2.5">
            <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-red-400 opacity-75"></span>
            <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-red-500"></span>
          </span>
          <span className="text-red-500 dark:text-red-400 font-medium">Outage</span>
        </div>
      </div>

      {/* Map Visualization */}
      <ComposableMap
        projection="geoMercator"
        projectionConfig={{ scale: 120 }}
        className="h-full w-full outline-none"
      >
        <ZoomableGroup
          zoom={position.zoom}
          center={position.coordinates}
          onMoveEnd={(pos) => setPosition(pos)}
        >
          <Geographies geography={geoUrl}>
            {({ geographies }) =>
              geographies.map((geo) => (
                <Geography
                  key={geo.rsmKey}
                  geography={geo}
                  fill={isDark ? "#181c2b" : "#cbd5e1"}
                  stroke={isDark ? "#262d45" : "#94a3b8"}
                  strokeWidth={0.5}
                  style={{
                    default: { outline: "none" },
                    hover: { fill: isDark ? "#21273d" : "#94a3b8", outline: "none" },
                    pressed: { outline: "none" },
                  }}
                />
              ))
            }
          </Geographies>

          {/* Incident Markers */}
          {activeIncidents.map((inc) => {
            const colors = PROVIDER_COLORS[inc.provider] || {
              main: "#ef4444",
              glow: "rgba(239, 68, 68, 0.6)",
              ring: "rgba(239, 68, 68, 0.25)",
            };

            const isCritical = inc.severity === "critical";

            return (
              <Marker
                key={inc.id}
                coordinates={[inc.lon, inc.lat]}
                onMouseEnter={(e) => {
                  setHoveredIncident(inc);
                  setTooltipPos({ x: e.clientX, y: e.clientY });
                }}
                onMouseLeave={() => setHoveredIncident(null)}
                onClick={() => onSelectIncident?.(inc)}
                className="cursor-pointer"
              >
                {/* Concentric pulsing rings like ThousandEyes */}
                <circle
                  r={isCritical ? 16 : 12}
                  fill={isCritical ? "rgba(239, 68, 68, 0.2)" : colors.ring}
                  className="animate-ping-slow"
                />
                <circle
                  r={isCritical ? 10 : 8}
                  fill={isCritical ? "rgba(239, 68, 68, 0.35)" : colors.ring}
                />
                <circle
                  r={isCritical ? 5 : 4}
                  fill={isCritical ? "#ef4444" : colors.main}
                  stroke="#ffffff"
                  strokeWidth={1}
                />
              </Marker>
            );
          })}
        </ZoomableGroup>
      </ComposableMap>

      {/* If no active incidents */}
      {activeIncidents.length === 0 && (
        <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 z-10 flex flex-col items-center space-y-2 rounded-xl border border-emerald-500/20 bg-emerald-500/10 px-6 py-4 text-center backdrop-blur-md shadow-lg">
          <ShieldCheck className="h-8 w-8 text-emerald-500 dark:text-emerald-400" />
          <div>
            <p className="font-semibold text-emerald-700 dark:text-emerald-300">All Cloud Services Operational</p>
            <p className="text-xs text-slate-500 dark:text-slate-400">No active incidents detected across monitored providers</p>
          </div>
        </div>
      )}

      {/* Floating Hover Tooltip */}
      {hoveredIncident && tooltipPos && (
        <div
          className="fixed z-50 pointer-events-none rounded-xl border border-card-border bg-card/95 p-3.5 shadow-2xl backdrop-blur-md max-w-xs text-xs animate-fade-in text-foreground"
          style={{
            left: `${tooltipPos.x + 15}px`,
            top: `${tooltipPos.y - 40}px`,
          }}
        >
          <div className="flex items-center justify-between gap-2 mb-1.5">
            <span
              className="font-bold uppercase tracking-wider text-[10px] px-1.5 py-0.5 rounded"
              style={{
                backgroundColor: `${PROVIDER_COLORS[hoveredIncident.provider]?.main}25`,
                color: PROVIDER_COLORS[hoveredIncident.provider]?.main,
              }}
            >
              {hoveredIncident.provider}
            </span>
            <span className="font-mono text-slate-500 dark:text-slate-400">
              {formatTimeAgo(hoveredIncident.started_at)}
            </span>
          </div>

          <p className="font-bold text-foreground text-sm leading-snug mb-1">
            {hoveredIncident.title}
          </p>

          <p className="text-slate-600 dark:text-slate-300 text-[11px] line-clamp-2 mb-2">
            {hoveredIncident.description || "Active service event reported."}
          </p>

          <div className="flex items-center justify-between border-t border-card-border pt-2 text-[10px] text-slate-500 dark:text-slate-400 font-mono">
            <span>Region: {hoveredIncident.region}</span>
            <span>Duration: {formatDuration(hoveredIncident.started_at)}</span>
          </div>
        </div>
      )}
    </div>
  );
}
