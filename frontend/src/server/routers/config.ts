import { z } from "zod";
import { router, publicProcedure, BACKEND_URL } from "../trpc";
import type { AppConfig } from "@/types";

export const configRouter = router({
  get: publicProcedure.query(async () => {
    const res = await fetch(`${BACKEND_URL}/api/config`, { cache: "no-store" });
    if (!res.ok) {
      throw new Error(`Failed to fetch config: ${res.statusText}`);
    }
    return (await res.json()) as AppConfig;
  }),

  update: publicProcedure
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
      const res = await fetch(`${BACKEND_URL}/api/config`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
      if (!res.ok) {
        throw new Error(`Failed to update config: ${res.statusText}`);
      }
      return (await res.json()) as AppConfig;
    }),
});
