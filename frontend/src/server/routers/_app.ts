import { router } from "../trpc";
import { statusRouter } from "./status";
import { setupRouter } from "./setup";
import { configRouter } from "./config";
import { alertsRouter } from "./alerts";
import { historyRouter } from "./history";

export const appRouter = router({
  status: statusRouter,
  setup: setupRouter,
  config: configRouter,
  alerts: alertsRouter,
  history: historyRouter,
});

export type AppRouter = typeof appRouter;
