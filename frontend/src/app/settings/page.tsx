"use client";

import { useState } from "react";
import { trpc } from "@/lib/trpc";
import {
  Sliders,
  Bell,
  Radio,
  History,
  Plus,
  Trash2,
  Send,
  Save,
  CheckCircle2,
  XCircle,
  Clock,
} from "lucide-react";

export default function SettingsPage() {
  const [activeTab, setActiveTab] = useState<"sources" | "channels" | "rules" | "history">("sources");

  // Config data
  const { data: configData, refetch: refetchConfig } = trpc.config.get.useQuery();
  const updateConfig = trpc.config.update.useMutation();

  // Channels data
  const { data: channelsData, refetch: refetchChannels } = trpc.alerts.listChannels.useQuery();
  const channels = channelsData ?? [];
  const createChannel = trpc.alerts.createChannel.useMutation();
  const deleteChannel = trpc.alerts.deleteChannel.useMutation();
  const testChannel = trpc.alerts.testChannel.useMutation();

  // Rules data
  const { data: rulesData, refetch: refetchRules } = trpc.alerts.listRules.useQuery();
  const rules = rulesData ?? [];
  const createRule = trpc.alerts.createRule.useMutation();
  const deleteRule = trpc.alerts.deleteRule.useMutation();

  // History data
  const { data: alertHistoryData } = trpc.alerts.listHistory.useQuery();
  const alertHistory = alertHistoryData ?? [];

  // Sources local edit state
  const [pollInterval, setPollInterval] = useState<number | null>(null);
  const [retentionDays, setRetentionDays] = useState<number | null>(null);
  const [saveSuccess, setSaveSuccess] = useState(false);

  // New Channel Modal/Form
  const [showChannelModal, setShowChannelModal] = useState(false);
  const [newChName, setNewChName] = useState("");
  const [newChType, setNewChType] = useState<"slack" | "teams" | "email" | "webhook">("slack");
  const [newChUrl, setNewChUrl] = useState("");
  const [testResult, setTestResult] = useState<string | null>(null);

  // New Rule Modal/Form
  const [showRuleModal, setShowRuleModal] = useState(false);
  const [newRuleName, setNewRuleName] = useState("");
  const [newRuleProvider, setNewRuleProvider] = useState("all");
  const [newRuleSeverity, setNewRuleSeverity] = useState<string[]>(["critical", "warning"]);
  const [newRuleChannels, setNewRuleChannels] = useState<string[]>([]);
  const [newRuleCooldown, setNewRuleCooldown] = useState(15);

  const effectivePollInterval = pollInterval ?? configData?.poll_interval_seconds ?? 60;
  const effectiveRetention = retentionDays ?? configData?.retention_days ?? 30;

  const handleSaveSources = async () => {
    if (!configData) return;
    await updateConfig.mutateAsync({
      poll_interval_seconds: effectivePollInterval,
      retention_days: effectiveRetention,
      providers: configData.providers,
    });
    setSaveSuccess(true);
    setTimeout(() => setSaveSuccess(false), 3000);
    refetchConfig();
  };

  const handleCreateChannel = async (e: React.FormEvent) => {
    e.preventDefault();
    await createChannel.mutateAsync({
      name: newChName,
      type: newChType,
      config: { url: newChUrl },
    });
    setShowChannelModal(false);
    setNewChName("");
    setNewChUrl("");
    setTestResult(null);
    refetchChannels();
  };

  const handleTestChannel = async () => {
    try {
      setTestResult("Sending test...");
      const res = await testChannel.mutateAsync({
        name: newChName || "Test",
        type: newChType,
        config: { url: newChUrl },
      });
      setTestResult(res.message);
    } catch (err: any) {
      setTestResult(`Error: ${err.message}`);
    }
  };

  const handleCreateRule = async (e: React.FormEvent) => {
    e.preventDefault();
    await createRule.mutateAsync({
      name: newRuleName,
      provider: newRuleProvider,
      severity_filter: newRuleSeverity,
      channel_ids: newRuleChannels,
      cooldown_minutes: newRuleCooldown,
    });
    setShowRuleModal(false);
    setNewRuleName("");
    refetchRules();
  };

  return (
    <div className="mx-auto max-w-6xl space-y-6 text-foreground">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-card-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-wide">System Settings & Alerts</h1>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            Manage data polling, notifications, incident alert triggers, and webhook integrations.
          </p>
        </div>
      </div>

      {/* Tabs */}
      <div className="flex space-x-2 border-b border-card-border pb-px">
        <button
          onClick={() => setActiveTab("sources")}
          className={`flex items-center space-x-2 border-b-2 px-4 py-2 text-sm font-medium transition-colors ${
            activeTab === "sources"
              ? "border-orange-500 text-orange-500 dark:text-orange-400 font-bold"
              : "border-transparent text-slate-500 dark:text-slate-400 hover:text-foreground"
          }`}
        >
          <Sliders className="h-4 w-4" />
          <span>Sources & Polling</span>
        </button>

        <button
          onClick={() => setActiveTab("channels")}
          className={`flex items-center space-x-2 border-b-2 px-4 py-2 text-sm font-medium transition-colors ${
            activeTab === "channels"
              ? "border-orange-500 text-orange-500 dark:text-orange-400 font-bold"
              : "border-transparent text-slate-500 dark:text-slate-400 hover:text-foreground"
          }`}
        >
          <Radio className="h-4 w-4" />
          <span>Alert Channels ({channels.length})</span>
        </button>

        <button
          onClick={() => setActiveTab("rules")}
          className={`flex items-center space-x-2 border-b-2 px-4 py-2 text-sm font-medium transition-colors ${
            activeTab === "rules"
              ? "border-orange-500 text-orange-500 dark:text-orange-400 font-bold"
              : "border-transparent text-slate-500 dark:text-slate-400 hover:text-foreground"
          }`}
        >
          <Bell className="h-4 w-4" />
          <span>Alert Rules ({rules.length})</span>
        </button>

        <button
          onClick={() => setActiveTab("history")}
          className={`flex items-center space-x-2 border-b-2 px-4 py-2 text-sm font-medium transition-colors ${
            activeTab === "history"
              ? "border-orange-500 text-orange-500 dark:text-orange-400 font-bold"
              : "border-transparent text-slate-500 dark:text-slate-400 hover:text-foreground"
          }`}
        >
          <History className="h-4 w-4" />
          <span>Alert Dispatch Log</span>
        </button>
      </div>

      {/* TAB 1: Sources & Polling */}
      {activeTab === "sources" && (
        <div className="rounded-2xl border border-card-border bg-card/80 p-6 backdrop-blur-md space-y-6 shadow-md">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
              Engine Polling Configuration
            </h2>
            {saveSuccess && (
              <span className="flex items-center space-x-1.5 text-xs text-emerald-600 dark:text-emerald-400 font-medium">
                <CheckCircle2 className="h-4 w-4" />
                <span>Saved successfully</span>
              </span>
            )}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="space-y-4 rounded-xl border border-card-border bg-slate-50 dark:bg-[#0d0f17] p-5">
              <div>
                <div className="flex items-center justify-between mb-2">
                  <label className="text-sm font-medium text-foreground flex items-center space-x-2">
                    <Clock className="h-4 w-4 text-orange-500" />
                    <span>Global Polling Interval:</span>
                  </label>
                  <span className="font-mono text-orange-500 font-bold text-sm">
                    {effectivePollInterval}s
                  </span>
                </div>
                <input
                  type="range"
                  min="15"
                  max="300"
                  step="15"
                  value={effectivePollInterval}
                  onChange={(e) => setPollInterval(Number(e.target.value))}
                  className="w-full accent-orange-500 cursor-pointer"
                />
              </div>

              <div>
                <label className="block text-sm font-medium text-foreground mb-2">
                  PostgreSQL Incident Retention:
                </label>
                <select
                  value={effectiveRetention}
                  onChange={(e) => setRetentionDays(Number(e.target.value))}
                  className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-sm text-foreground focus:outline-none focus:border-orange-500"
                >
                  <option value={7}>7 Days</option>
                  <option value={30}>30 Days</option>
                  <option value={90}>90 Days</option>
                  <option value={365}>365 Days (1 Year)</option>
                </select>
              </div>
            </div>

            <div className="space-y-2 rounded-xl border border-card-border bg-slate-50 dark:bg-[#0d0f17] p-5">
              <span className="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Monitored Provider Endpoints
              </span>
              <div className="space-y-2 pt-2 text-xs">
                <div className="flex items-center justify-between border-b border-card-border pb-1.5">
                  <span className="text-foreground">Amazon Web Services</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">RSS Stream active</span>
                </div>
                <div className="flex items-center justify-between border-b border-card-border pb-1.5">
                  <span className="text-foreground">Microsoft Azure</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">HTML Matrix active</span>
                </div>
                <div className="flex items-center justify-between border-b border-card-border pb-1.5">
                  <span className="text-foreground">Google Cloud</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">Incidents API active</span>
                </div>
                <div className="flex items-center justify-between border-b border-card-border pb-1.5">
                  <span className="text-foreground">GitHub</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">Status API active</span>
                </div>
                <div className="flex items-center justify-between border-b border-card-border pb-1.5">
                  <span className="text-foreground">GitLab</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">Status API active</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-foreground">Cloudflare</span>
                  <span className="text-emerald-600 dark:text-emerald-400 font-mono">Edge API active</span>
                </div>
              </div>
            </div>
          </div>

          <div className="flex justify-end pt-4 border-t border-card-border">
            <button
              onClick={handleSaveSources}
              disabled={updateConfig.isPending}
              className="flex items-center space-x-2 rounded-xl bg-orange-500 px-6 py-2.5 text-sm font-bold text-white shadow-lg shadow-orange-500/20 hover:bg-orange-600 transition-colors"
            >
              <Save className="h-4 w-4" />
              <span>{updateConfig.isPending ? "Saving..." : "Save Settings"}</span>
            </button>
          </div>
        </div>
      )}

      {/* TAB 2: Alert Channels */}
      {activeTab === "channels" && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
              Notification Channels
            </h2>
            <button
              onClick={() => setShowChannelModal(true)}
              className="flex items-center space-x-1.5 rounded-xl bg-orange-500 px-4 py-2 text-xs font-bold text-white hover:bg-orange-600 transition-colors shadow"
            >
              <Plus className="h-4 w-4" />
              <span>Add Channel</span>
            </button>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {channels.map((ch) => (
              <div
                key={ch.id}
                className="flex flex-col justify-between rounded-xl border border-card-border bg-card p-4 shadow-md backdrop-blur-md"
              >
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="rounded bg-orange-500/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-orange-500 dark:text-orange-400">
                      {ch.type}
                    </span>
                    <button
                      onClick={() => deleteChannel.mutate({ id: ch.id }, { onSuccess: () => refetchChannels() })}
                      className="text-slate-400 hover:text-red-500 transition-colors"
                    >
                      <Trash2 className="h-4 w-4" />
                    </button>
                  </div>
                  <h3 className="font-bold text-foreground text-sm">{ch.name}</h3>
                  <p className="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate mt-1">
                    {ch.config?.url || "Configured"}
                  </p>
                </div>

                <div className="mt-4 flex items-center justify-between border-t border-card-border pt-3">
                  <span className="text-[10px] text-slate-500">
                    Created {new Date(ch.created_at).toLocaleDateString()}
                  </span>
                  <span className="flex items-center space-x-1 text-[11px] text-emerald-600 dark:text-emerald-400 font-medium">
                    <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    <span>Active</span>
                  </span>
                </div>
              </div>
            ))}

            {channels.length === 0 && (
              <div className="col-span-full rounded-xl border border-dashed border-card-border bg-card/40 p-8 text-center">
                <Radio className="mx-auto h-8 w-8 text-slate-400 mb-2" />
                <p className="text-sm font-semibold text-foreground">No alert channels configured</p>
                <p className="text-xs text-slate-500 dark:text-slate-400 mt-1">
                  Add Slack, Microsoft Teams, Email, or Custom Webhooks to receive outage notifications.
                </p>
              </div>
            )}
          </div>
        </div>
      )}

      {/* TAB 3: Alert Rules */}
      {activeTab === "rules" && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
              Trigger Rules
            </h2>
            <button
              onClick={() => setShowRuleModal(true)}
              className="flex items-center space-x-1.5 rounded-xl bg-orange-500 px-4 py-2 text-xs font-bold text-white hover:bg-orange-600 transition-colors shadow"
            >
              <Plus className="h-4 w-4" />
              <span>Create Rule</span>
            </button>
          </div>

          <div className="space-y-3">
            {rules.map((rule) => (
              <div
                key={rule.id}
                className="flex items-center justify-between rounded-xl border border-card-border bg-card p-4 shadow-md backdrop-blur-md"
              >
                <div className="space-y-1">
                  <div className="flex items-center space-x-2">
                    <h3 className="font-bold text-foreground text-sm">{rule.name}</h3>
                    <span className="rounded bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[10px] font-mono text-slate-600 dark:text-slate-300 uppercase">
                      {rule.provider}
                    </span>
                  </div>
                  <div className="flex items-center space-x-3 text-xs text-slate-500 dark:text-slate-400">
                    <span>
                      Severities: <strong className="text-foreground">{rule.severity_filter.join(", ")}</strong>
                    </span>
                    <span>•</span>
                    <span>
                      Cooldown: <strong className="text-foreground">{rule.cooldown_minutes}m</strong>
                    </span>
                    <span>•</span>
                    <span>
                      Channels: <strong className="text-foreground">{rule.channel_ids.length}</strong>
                    </span>
                  </div>
                </div>

                <button
                  onClick={() => deleteRule.mutate({ id: rule.id }, { onSuccess: () => refetchRules() })}
                  className="text-slate-400 hover:text-red-500 transition-colors p-2"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            ))}

            {rules.length === 0 && (
              <div className="rounded-xl border border-dashed border-card-border bg-card/40 p-8 text-center">
                <Bell className="mx-auto h-8 w-8 text-slate-400 mb-2" />
                <p className="text-sm font-semibold text-foreground">No alert rules configured</p>
                <p className="text-xs text-slate-500 dark:text-slate-400 mt-1">
                  Create rules to route specific provider or severity incidents to your channels.
                </p>
              </div>
            )}
          </div>
        </div>
      )}

      {/* TAB 4: Alert History */}
      {activeTab === "history" && (
        <div className="rounded-xl border border-card-border bg-card p-4 backdrop-blur-md overflow-hidden shadow-md">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-card-border text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                <tr>
                  <th className="py-2 px-3">Sent At</th>
                  <th className="py-2 px-3">Channel</th>
                  <th className="py-2 px-3">Provider</th>
                  <th className="py-2 px-3">Incident Title</th>
                  <th className="py-2 px-3">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-card-border font-mono">
                {alertHistory.map((item) => (
                  <tr key={item.id} className="hover:bg-card-hover">
                    <td className="py-2.5 px-3 text-slate-500 dark:text-slate-400">
                      {new Date(item.sent_at).toLocaleString()}
                    </td>
                    <td className="py-2.5 px-3 font-semibold text-foreground">
                      {item.channel_name || item.channel_id}
                    </td>
                    <td className="py-2.5 px-3 uppercase text-orange-500">{item.provider}</td>
                    <td className="py-2.5 px-3 font-sans text-slate-600 dark:text-slate-300 max-w-md truncate">
                      {item.incident_title}
                    </td>
                    <td className="py-2.5 px-3">
                      {item.success ? (
                        <span className="inline-flex items-center space-x-1 text-emerald-600 dark:text-emerald-400">
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          <span>Delivered</span>
                        </span>
                      ) : (
                        <span className="inline-flex items-center space-x-1 text-red-500" title={item.response}>
                          <XCircle className="h-3.5 w-3.5" />
                          <span>Failed</span>
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
                {alertHistory.length === 0 && (
                  <tr>
                    <td colSpan={5} className="py-8 text-center text-slate-400 font-sans">
                      No alert dispatch events recorded yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Modal: Add Channel */}
      {showChannelModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 dark:bg-black/80 p-4 backdrop-blur-sm animate-fade-in">
          <form
            onSubmit={handleCreateChannel}
            className="w-full max-w-md rounded-2xl border border-card-border bg-card p-6 shadow-2xl space-y-4"
          >
            <h2 className="text-base font-bold text-foreground">Add Alert Channel</h2>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Type</label>
              <select
                value={newChType}
                onChange={(e) => setNewChType(e.target.value as any)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              >
                <option value="slack">Slack Webhook</option>
                <option value="teams">Microsoft Teams Webhook</option>
                <option value="webhook">Generic HTTP Webhook</option>
                <option value="email">SMTP Email</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Channel Name</label>
              <input
                type="text"
                required
                placeholder="e.g. #ops-slack"
                value={newChName}
                onChange={(e) => setNewChName(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Webhook URL / Endpoint</label>
              <input
                type="url"
                required
                placeholder="https://..."
                value={newChUrl}
                onChange={(e) => setNewChUrl(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              />
            </div>

            {newChUrl && (
              <div className="flex items-center justify-between pt-1">
                <button
                  type="button"
                  onClick={handleTestChannel}
                  disabled={testChannel.isPending}
                  className="flex items-center space-x-1.5 text-xs text-orange-500 hover:text-orange-600 font-semibold"
                >
                  <Send className="h-3.5 w-3.5" />
                  <span>Test Channel</span>
                </button>
                {testResult && <span className="text-[11px] font-mono text-foreground">{testResult}</span>}
              </div>
            )}

            <div className="flex justify-end space-x-2 pt-4 border-t border-card-border">
              <button
                type="button"
                onClick={() => setShowChannelModal(false)}
                className="rounded-lg px-4 py-2 text-xs font-semibold text-slate-500 hover:text-foreground"
              >
                Cancel
              </button>
              <button
                type="submit"
                className="rounded-lg bg-orange-500 px-4 py-2 text-xs font-bold text-white hover:bg-orange-600 shadow"
              >
                Save Channel
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Modal: Add Rule */}
      {showRuleModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 dark:bg-black/80 p-4 backdrop-blur-sm animate-fade-in">
          <form
            onSubmit={handleCreateRule}
            className="w-full max-w-md rounded-2xl border border-card-border bg-card p-6 shadow-2xl space-y-4"
          >
            <h2 className="text-base font-bold text-foreground">Create Trigger Rule</h2>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Rule Name</label>
              <input
                type="text"
                required
                placeholder="e.g. Critical AWS & Azure Outages"
                value={newRuleName}
                onChange={(e) => setNewRuleName(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Provider Filter</label>
              <select
                value={newRuleProvider}
                onChange={(e) => setNewRuleProvider(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              >
                <option value="all">All Providers</option>
                <option value="aws">AWS only</option>
                <option value="azure">Azure only</option>
                <option value="google">Google Cloud only</option>
                <option value="github">GitHub only</option>
                <option value="gitlab">GitLab only</option>
                <option value="cloudflare">Cloudflare only</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Target Channels</label>
              <div className="space-y-1 max-h-32 overflow-y-auto rounded-lg border border-card-border bg-card p-2">
                {channels.map((ch) => (
                  <label key={ch.id} className="flex items-center space-x-2 text-xs text-foreground cursor-pointer">
                    <input
                      type="checkbox"
                      checked={newRuleChannels.includes(ch.id)}
                      onChange={(e) => {
                        if (e.target.checked) setNewRuleChannels([...newRuleChannels, ch.id]);
                        else setNewRuleChannels(newRuleChannels.filter((id) => id !== ch.id));
                      }}
                      className="rounded border-card-border text-orange-500 focus:ring-0"
                    />
                    <span>{ch.name} ({ch.type})</span>
                  </label>
                ))}
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1">Anti-Spam Cooldown (Minutes)</label>
              <input
                type="number"
                min="1"
                max="1440"
                value={newRuleCooldown}
                onChange={(e) => setNewRuleCooldown(Number(e.target.value))}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-xs text-foreground"
              />
            </div>

            <div className="flex justify-end space-x-2 pt-4 border-t border-card-border">
              <button
                type="button"
                onClick={() => setShowRuleModal(false)}
                className="rounded-lg px-4 py-2 text-xs font-semibold text-slate-500 hover:text-foreground"
              >
                Cancel
              </button>
              <button
                type="submit"
                className="rounded-lg bg-orange-500 px-4 py-2 text-xs font-bold text-white hover:bg-orange-600 shadow"
              >
                Save Rule
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
