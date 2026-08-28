"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Clock, ArrowRight, ArrowLeft, Send, Sparkles } from "lucide-react";
import { trpc } from "@/lib/trpc";

const AWS_REGIONS = [
  "us-east-1", "us-east-2", "us-west-1", "us-west-2",
  "eu-west-1", "eu-central-1", "ap-southeast-1", "ap-northeast-1", "sa-east-1"
];

const AWS_SERVICES = [
  "ec2", "s3", "rds", "lambda", "cloudfront", "dynamodb", "ecs", "eks", "sqs", "sns"
];

export function SetupWizard() {
  const router = useRouter();
  const [step, setStep] = useState(1);

  // Form State
  const [pollInterval, setPollInterval] = useState(60);
  const [retentionDays, setRetentionDays] = useState(30);

  const [awsEnabled, setAwsEnabled] = useState(true);
  const [awsRegions] = useState<string[]>(AWS_REGIONS);
  const [awsServices] = useState<string[]>(AWS_SERVICES);

  const [azureEnabled, setAzureEnabled] = useState(true);
  const [googleEnabled, setGoogleEnabled] = useState(true);
  const [githubEnabled, setGithubEnabled] = useState(true);
  const [gitlabEnabled, setGitlabEnabled] = useState(true);
  const [cloudflareEnabled, setCloudflareEnabled] = useState(true);

  // Channel Setup
  const [channelType, setChannelType] = useState<"slack" | "teams" | "email" | "webhook">("slack");
  const [channelName, setChannelName] = useState("");
  const [webhookUrl, setWebhookUrl] = useState("");
  const [testResult, setTestResult] = useState<string | null>(null);

  const completeSetup = trpc.setup.complete.useMutation();
  const testChannel = trpc.alerts.testChannel.useMutation();
  const createChannel = trpc.alerts.createChannel.useMutation();

  const handleTest = async () => {
    try {
      setTestResult("Sending test alert...");
      const res = await testChannel.mutateAsync({
        name: channelName || "Test Channel",
        type: channelType,
        config: { url: webhookUrl },
      });
      setTestResult(res.message);
    } catch (err: any) {
      setTestResult(`Error: ${err.message}`);
    }
  };

  const handleFinish = async () => {
    // 1. Create alert channel if specified
    if (channelName && webhookUrl) {
      try {
        await createChannel.mutateAsync({
          name: channelName,
          type: channelType,
          config: { url: webhookUrl },
        });
      } catch (err) {
        console.error("Failed creating alert channel during setup:", err);
      }
    }

    // 2. Complete setup
    await completeSetup.mutateAsync({
      poll_interval_seconds: pollInterval,
      retention_days: retentionDays,
      providers: {
        aws: { enabled: awsEnabled, regions: awsRegions, services: awsServices },
        azure: { enabled: azureEnabled },
        google: { enabled: googleEnabled },
        github: { enabled: githubEnabled },
        gitlab: { enabled: gitlabEnabled },
        cloudflare: { enabled: cloudflareEnabled },
      },
    });

    router.push("/");
    router.refresh();
  };

  return (
    <div className="mx-auto max-w-3xl rounded-2xl border border-card-border bg-card/90 p-6 md:p-8 shadow-2xl backdrop-blur-xl text-foreground">
      {/* Wizard Header */}
      <div className="flex items-center space-x-3 border-b border-card-border pb-6 mb-6">
        <img
          src="/logo.png"
          alt="Racoon Logo"
          className="h-12 w-12 rounded-xl object-cover ring-1 ring-cyan-500/40 shadow-md shadow-cyan-500/20"
        />
        <div>
          <h1 className="text-xl font-bold tracking-wide">
            Welcome to Racoon Cloud Health
          </h1>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            Zero-config initial setup — Configure your cloud providers, intervals, and alerts.
          </p>
        </div>
      </div>

      {/* Stepper Progress */}
      <div className="flex items-center justify-between mb-8 px-2">
        <div className={`flex items-center space-x-2 text-xs font-semibold ${step >= 1 ? "text-orange-500 dark:text-orange-400" : "text-slate-400"}`}>
          <span className={`flex h-6 w-6 items-center justify-center rounded-full border text-[11px] ${step >= 1 ? "border-orange-500 bg-orange-500/20 text-orange-500" : "border-card-border"}`}>1</span>
          <span>Data Sources</span>
        </div>
        <div className={`h-0.5 flex-1 mx-4 ${step >= 2 ? "bg-orange-500" : "bg-card-border"}`} />
        <div className={`flex items-center space-x-2 text-xs font-semibold ${step >= 2 ? "text-orange-500 dark:text-orange-400" : "text-slate-400"}`}>
          <span className={`flex h-6 w-6 items-center justify-center rounded-full border text-[11px] ${step >= 2 ? "border-orange-500 bg-orange-500/20 text-orange-500" : "border-card-border"}`}>2</span>
          <span>Polling & Engine</span>
        </div>
        <div className={`h-0.5 flex-1 mx-4 ${step >= 3 ? "bg-orange-500" : "bg-card-border"}`} />
        <div className={`flex items-center space-x-2 text-xs font-semibold ${step >= 3 ? "text-orange-500 dark:text-orange-400" : "text-slate-400"}`}>
          <span className={`flex h-6 w-6 items-center justify-center rounded-full border text-[11px] ${step >= 3 ? "border-orange-500 bg-orange-500/20 text-orange-500" : "border-card-border"}`}>3</span>
          <span>Alerts & Notifications</span>
        </div>
      </div>

      {/* STEP 1: Providers */}
      {step === 1 && (
        <div className="space-y-6">
          <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
            Select Cloud & Dev Services to Monitor
          </h2>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {/* AWS */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#ff9900]" />
                  <span className="font-bold text-foreground text-sm">Amazon Web Services</span>
                </div>
                <input
                  type="checkbox"
                  checked={awsEnabled}
                  onChange={(e) => setAwsEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                Monitors global RSS feed for EC2, S3, RDS, Lambda and more.
              </p>
            </div>

            {/* Azure */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#0078d4]" />
                  <span className="font-bold text-foreground text-sm">Microsoft Azure</span>
                </div>
                <input
                  type="checkbox"
                  checked={azureEnabled}
                  onChange={(e) => setAzureEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                Public HTML status & regional outage matrix scraping.
              </p>
            </div>

            {/* Google Cloud */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#4285f4]" />
                  <span className="font-bold text-foreground text-sm">Google Cloud</span>
                </div>
                <input
                  type="checkbox"
                  checked={googleEnabled}
                  onChange={(e) => setGoogleEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                status.cloud.google.com JSON incidents feed.
              </p>
            </div>

            {/* GitHub */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#24292f] dark:bg-[#e6edf3]" />
                  <span className="font-bold text-foreground text-sm">GitHub</span>
                </div>
                <input
                  type="checkbox"
                  checked={githubEnabled}
                  onChange={(e) => setGithubEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                githubstatus.com API for Git, Actions, API & Pages.
              </p>
            </div>

            {/* GitLab */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#fc6d26]" />
                  <span className="font-bold text-foreground text-sm">GitLab</span>
                </div>
                <input
                  type="checkbox"
                  checked={gitlabEnabled}
                  onChange={(e) => setGitlabEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                status.gitlab.com API for CI/CD, Container Registry & Core.
              </p>
            </div>

            {/* Cloudflare */}
            <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm">
              <label className="flex items-center justify-between cursor-pointer">
                <div className="flex items-center space-x-2.5">
                  <span className="h-3 w-3 rounded-full bg-[#f48120]" />
                  <span className="font-bold text-foreground text-sm">Cloudflare</span>
                </div>
                <input
                  type="checkbox"
                  checked={cloudflareEnabled}
                  onChange={(e) => setCloudflareEnabled(e.target.checked)}
                  className="rounded border-card-border bg-card text-orange-500 focus:ring-0"
                />
              </label>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                cloudflarestatus.com API for CDN, DNS & Edge network.
              </p>
            </div>
          </div>
        </div>
      )}

      {/* STEP 2: Polling & Intervals */}
      {step === 2 && (
        <div className="space-y-6">
          <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
            Polling Frequency & Data Retention
          </h2>

          <div className="rounded-xl border border-card-border bg-card p-5 space-y-4 shadow-sm">
            <div>
              <div className="flex items-center justify-between mb-2">
                <label className="text-sm font-medium text-foreground flex items-center space-x-2">
                  <Clock className="h-4 w-4 text-orange-500" />
                  <span>Polling Interval:</span>
                </label>
                <span className="font-mono text-orange-500 font-bold text-sm">
                  {pollInterval} seconds
                </span>
              </div>
              <input
                type="range"
                min="15"
                max="300"
                step="15"
                value={pollInterval}
                onChange={(e) => setPollInterval(Number(e.target.value))}
                className="w-full accent-orange-500 cursor-pointer"
              />
              <div className="flex justify-between text-[10px] text-slate-400 mt-1 font-mono">
                <span>15s (Aggressive)</span>
                <span>60s (Recommended)</span>
                <span>300s (5 min)</span>
              </div>
            </div>

            <div className="border-t border-card-border pt-4">
              <label className="block text-sm font-medium text-foreground mb-2">
                Historical Incident Retention (PostgreSQL):
              </label>
              <select
                value={retentionDays}
                onChange={(e) => setRetentionDays(Number(e.target.value))}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-sm text-foreground focus:outline-none focus:border-orange-500"
              >
                <option value={7}>7 Days</option>
                <option value={30}>30 Days (Recommended)</option>
                <option value={90}>90 Days (3 Months)</option>
                <option value={365}>365 Days (1 Year)</option>
              </select>
            </div>
          </div>
        </div>
      )}

      {/* STEP 3: Alerts */}
      {step === 3 && (
        <div className="space-y-6">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-wider text-foreground">
              Configure Alert Channel (Optional)
            </h2>
            <span className="text-xs text-slate-400">You can also configure this later</span>
          </div>

          <div className="rounded-xl border border-card-border bg-card p-5 space-y-4 shadow-sm">
            <div>
              <label className="block text-xs font-semibold text-foreground mb-1.5">
                Channel Type
              </label>
              <div className="grid grid-cols-4 gap-2">
                {(["slack", "teams", "email", "webhook"] as const).map((t) => (
                  <button
                    key={t}
                    type="button"
                    onClick={() => setChannelType(t)}
                    className={`rounded-lg border px-3 py-2 text-xs font-semibold uppercase tracking-wider transition-colors ${
                      channelType === t
                        ? "border-orange-500 bg-orange-500/10 text-orange-500 font-bold"
                        : "border-card-border bg-card text-slate-500 hover:text-foreground"
                    }`}
                  >
                    {t}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1.5">
                Channel Name
              </label>
              <input
                type="text"
                placeholder="e.g. #devops-alerts"
                value={channelName}
                onChange={(e) => setChannelName(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-sm text-foreground focus:outline-none focus:border-orange-500"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-foreground mb-1.5">
                Webhook URL / Endpoint
              </label>
              <input
                type="url"
                placeholder="https://hooks.slack.com/services/..."
                value={webhookUrl}
                onChange={(e) => setWebhookUrl(e.target.value)}
                className="w-full rounded-lg border border-card-border bg-card px-3 py-2 text-sm text-foreground focus:outline-none focus:border-orange-500"
              />
            </div>

            {webhookUrl && (
              <div className="flex items-center justify-between pt-2">
                <button
                  type="button"
                  onClick={handleTest}
                  disabled={testChannel.isPending}
                  className="flex items-center space-x-1.5 rounded-lg border border-card-border bg-card px-3 py-1.5 text-xs font-medium text-foreground hover:bg-card-hover"
                >
                  <Send className="h-3.5 w-3.5" />
                  <span>{testChannel.isPending ? "Sending..." : "Test Notification"}</span>
                </button>
                {testResult && (
                  <span className="text-xs font-mono text-emerald-600 dark:text-emerald-400">{testResult}</span>
                )}
              </div>
            )}
          </div>
        </div>
      )}

      {/* Wizard Footer Navigation */}
      <div className="mt-8 flex items-center justify-between border-t border-card-border pt-5">
        {step > 1 ? (
          <button
            type="button"
            onClick={() => setStep((s) => s - 1)}
            className="flex items-center space-x-1.5 rounded-xl border border-card-border bg-card px-4 py-2 text-sm font-semibold text-foreground hover:bg-card-hover"
          >
            <ArrowLeft className="h-4 w-4" />
            <span>Back</span>
          </button>
        ) : (
          <div />
        )}

        {step < 3 ? (
          <button
            type="button"
            onClick={() => setStep((s) => s + 1)}
            className="flex items-center space-x-1.5 rounded-xl bg-orange-500 px-5 py-2 text-sm font-bold text-white shadow-lg shadow-orange-500/20 hover:bg-orange-600 transition-colors"
          >
            <span>Next</span>
            <ArrowRight className="h-4 w-4" />
          </button>
        ) : (
          <button
            type="button"
            onClick={handleFinish}
            disabled={completeSetup.isPending}
            className="flex items-center space-x-2 rounded-xl bg-emerald-500 px-6 py-2 text-sm font-bold text-white shadow-lg shadow-emerald-500/20 hover:bg-emerald-600 transition-colors"
          >
            <Sparkles className="h-4 w-4" />
            <span>{completeSetup.isPending ? "Launching..." : "Launch Monitor"}</span>
          </button>
        )}
      </div>
    </div>
  );
}
