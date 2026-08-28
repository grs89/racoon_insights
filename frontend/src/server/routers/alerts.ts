import { z } from "zod";
import { router, publicProcedure, BACKEND_URL } from "../trpc";
import type { AlertChannel, AlertRule, AlertHistoryItem } from "@/types";

export const alertsRouter = router({
  listChannels: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/alerts/channels`, { cache: "no-store" });
      if (!res.ok) return [] as AlertChannel[];
      const data = await res.json();
      return (data || []) as AlertChannel[];
    } catch {
      return [] as AlertChannel[];
    }
  }),

  createChannel: publicProcedure
    .input(
      z.object({
        name: z.string().min(1),
        type: z.enum(["slack", "teams", "email", "webhook"]),
        config: z.record(z.any()),
      })
    )
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/alerts/channels`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
      if (!res.ok) throw new Error("Failed to create alert channel");
      return (await res.json()) as AlertChannel;
    }),

  deleteChannel: publicProcedure
    .input(z.object({ id: z.string() }))
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/alerts/channels/${input.id}`, {
        method: "DELETE",
      });
      if (!res.ok) throw new Error("Failed to delete alert channel");
      return { success: true };
    }),

  testChannel: publicProcedure
    .input(
      z.object({
        name: z.string(),
        type: z.string(),
        config: z.record(z.any()),
      })
    )
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/alerts/channels/test`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
      const data = await res.json();
      if (!res.ok || !data.success) {
        throw new Error(data.error || "Failed to send test alert");
      }
      return data as { success: boolean; message: string };
    }),

  listRules: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/alerts/rules`, { cache: "no-store" });
      if (!res.ok) return [] as AlertRule[];
      const data = await res.json();
      return (data || []) as AlertRule[];
    } catch {
      return [] as AlertRule[];
    }
  }),

  createRule: publicProcedure
    .input(
      z.object({
        name: z.string().min(1),
        provider: z.string(),
        severity_filter: z.array(z.string()),
        channel_ids: z.array(z.string()),
        cooldown_minutes: z.number().min(1),
      })
    )
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/alerts/rules`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
      if (!res.ok) throw new Error("Failed to create alert rule");
      return (await res.json()) as AlertRule;
    }),

  deleteRule: publicProcedure
    .input(z.object({ id: z.string() }))
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/alerts/rules/${input.id}`, {
        method: "DELETE",
      });
      if (!res.ok) throw new Error("Failed to delete alert rule");
      return { success: true };
    }),

  listHistory: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/alerts/history?limit=50`, { cache: "no-store" });
      if (!res.ok) return [] as AlertHistoryItem[];
      const data = await res.json();
      return (data || []) as AlertHistoryItem[];
    } catch {
      return [] as AlertHistoryItem[];
    }
  }),
});
