import { z } from "zod";
import { router, publicProcedure, BACKEND_URL } from "../trpc";
import type { Incident, ProviderSummary } from "@/types";

export const statusRouter = router({
  getAll: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/status`, { cache: "no-store" });
      if (!res.ok) {
        throw new Error(`Failed to fetch status: ${res.statusText}`);
      }
      return (await res.json()) as {
        providers: Record<string, Incident[]>;
        summaries: Record<string, ProviderSummary>;
        all: Incident[];
        last_fetched: string;
      };
    } catch (err: any) {
      return {
        providers: {},
        summaries: {},
        all: [],
        last_fetched: new Date().toISOString(),
        error: err.message,
      };
    }
  }),

  getByProvider: publicProcedure
    .input(z.object({ provider: z.string() }))
    .query(async ({ input }) => {
      const res = await fetch(`${BACKEND_URL}/api/status/${input.provider}`, { cache: "no-store" });
      if (!res.ok) {
        throw new Error(`Failed to fetch provider status: ${res.statusText}`);
      }
      return (await res.json()) as { provider: string; incidents: Incident[]; total: number };
    }),
});
