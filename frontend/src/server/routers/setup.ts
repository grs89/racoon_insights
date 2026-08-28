import { z } from "zod";
import { router, publicProcedure, BACKEND_URL } from "../trpc";
import type { AppConfig } from "@/types";

export const setupRouter = router({
  getStatus: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/setup/status`, { cache: "no-store" });
      if (!res.ok) {
        throw new Error(`Failed to fetch setup status: ${res.statusText}`);
      }
      return (await res.json()) as { setup_required: boolean; config: AppConfig };
    } catch {
      return { setup_required: false, config: null as any };
    }
  }),

  complete: publicProcedure
    .input(
      z.object({
        poll_interval_seconds: z.number().min(15).max(3600),
        retention_days: z.number().min(1).max(365),
        providers: z.record(
          z.object({
            enabled: z.boolean(),
            poll_interval_seconds: z.number().optional(),
            regions: z.array(z.string()).optional(),
            services: z.array(z.string()).optional(),
          })
        ),
      })
    )
    .mutation(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/setup/complete`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
      if (!res.ok) {
        const errorText = await res.text();
        throw new Error(`Failed to complete setup: ${errorText}`);
      }
      return (await res.json()) as { success: boolean; config: AppConfig };
    }),
});
