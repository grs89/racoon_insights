import { z } from "zod";
import { router, publicProcedure, BACKEND_URL } from "../trpc";
import type { Incident, TimelineBucket } from "@/types";

export const historyRouter = router({
  list: publicProcedure
    .input(
      z.object({
        provider: z.string().optional(),
        severity: z.string().optional(),
        status: z.string().optional(),
        limit: z.number().optional(),
        offset: z.number().optional(),
      })
    )
    .query(async ({ input }) => {
      const params = new URLSearchParams();
      if (input.provider) params.set("provider", input.provider);
      if (input.severity) params.set("severity", input.severity);
      if (input.status) params.set("status", input.status);
      if (input.limit) params.set("limit", input.limit.toString());
      if (input.offset) params.set("offset", input.offset.toString());

      const res = await fetch(`${BACKEND_URL}/api/history?${params.toString()}`, {
        cache: "no-store",
      });
      if (!res.ok) {
        return { incidents: [] as Incident[], total: 0, limit: 50, offset: 0 };
      }
      return (await res.json()) as {
        incidents: Incident[];
        total: number;
        limit: number;
        offset: number;
      };
    }),

  getTimeline: publicProcedure.query(async () => {
    try {
      const res = await fetch(`${BACKEND_URL}/api/history/timeline`, { cache: "no-store" });
      if (!res.ok) return { buckets: [] as TimelineBucket[] };
      return (await res.json()) as { buckets: TimelineBucket[] };
    } catch {
      return { buckets: [] as TimelineBucket[] };
    }
  }),
});
