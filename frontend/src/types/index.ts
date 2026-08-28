export type ProviderType = "aws" | "azure" | "google" | "github" | "gitlab" | "cloudflare";

export type SeverityType = "critical" | "warning" | "informational" | "ok";

export type IncidentStatus = "investigating" | "identified" | "monitoring" | "resolved" | "operational";

export interface Incident {
  id: string;
  provider: ProviderType;
  service: string;
  region: string;
  title: string;
  description: string;
  status: IncidentStatus;
  severity: SeverityType;
  lat: number;
  lon: number;
  started_at: string;
  resolved_at?: string | null;
  source_url: string;
  raw_data?: Record<string, unknown>;
}

export interface ProviderSummary {
  provider: ProviderType;
  name: string;
  status: "operational" | "degraded" | "outage";
  active_incidents: number;
  total_monitored: number;
  last_updated: string;
}

export interface TimelineBucket {
  timestamp: string;
  label: string;
  aws: number;
  azure: number;
  github: number;
  gitlab: number;
  cloudflare: number;
  google: number;
  total: number;
}

export interface AppConfig {
  setup_completed: boolean;
  poll_interval_seconds: number;
  retention_days: number;
  providers: Record<string, {
    enabled: boolean;
    poll_interval_seconds?: number;
    regions?: string[];
    services?: string[];
  }>;
}

export interface AlertChannel {
  id: string;
  name: string;
  type: "slack" | "teams" | "email" | "webhook";
  config: Record<string, any>;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface AlertRule {
  id: string;
  name: string;
  provider: string;
  severity_filter: string[];
  channel_ids: string[];
  enabled: boolean;
  cooldown_minutes: number;
  created_at: string;
  updated_at: string;
}

export interface AlertHistoryItem {
  id: string;
  rule_id: string;
  incident_id: string;
  channel_id: string;
  channel_name: string;
  provider: string;
  incident_title: string;
  sent_at: string;
  success: boolean;
  response: string;
}
