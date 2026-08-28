import { formatTimeAgo, formatDuration, cn } from "@/lib/utils";

// ─────────────────────────────────────────────────────────────────────────────
// cn (class name merger)
// ─────────────────────────────────────────────────────────────────────────────
describe("cn", () => {
  it("merges class names", () => {
    expect(cn("a", "b")).toBe("a b");
  });

  it("handles conditional falsy classes", () => {
    expect(cn("a", false && "b", undefined, null, "c")).toBe("a c");
  });

  it("handles Tailwind conflicts (last wins)", () => {
    const result = cn("text-red-500", "text-blue-500");
    expect(result).toBe("text-blue-500");
  });

  it("returns empty string for no inputs", () => {
    expect(cn()).toBe("");
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// formatTimeAgo
// ─────────────────────────────────────────────────────────────────────────────
describe("formatTimeAgo", () => {
  const now = Date.now();

  it('returns "just now" for times less than 1 minute ago', () => {
    const date = new Date(now - 30 * 1000).toISOString(); // 30 seconds ago
    expect(formatTimeAgo(date)).toBe("just now");
  });

  it("returns minutes ago for < 1 hour", () => {
    const date = new Date(now - 15 * 60 * 1000).toISOString(); // 15 minutes ago
    expect(formatTimeAgo(date)).toBe("15m ago");
  });

  it("returns hours ago for < 1 day", () => {
    const date = new Date(now - 3 * 60 * 60 * 1000).toISOString(); // 3 hours ago
    expect(formatTimeAgo(date)).toBe("3h ago");
  });

  it("returns days ago for >= 1 day", () => {
    const date = new Date(now - 2 * 24 * 60 * 60 * 1000).toISOString(); // 2 days ago
    expect(formatTimeAgo(date)).toBe("2d ago");
  });

  it("returns '1m ago' for exactly 1 minute", () => {
    const date = new Date(now - 60 * 1000).toISOString();
    expect(formatTimeAgo(date)).toBe("1m ago");
  });

  it("returns '1h ago' for exactly 1 hour", () => {
    const date = new Date(now - 60 * 60 * 1000).toISOString();
    expect(formatTimeAgo(date)).toBe("1h ago");
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// formatDuration
// ─────────────────────────────────────────────────────────────────────────────
describe("formatDuration", () => {
  const start = new Date("2026-08-28T10:00:00Z").toISOString();

  it("returns duration in minutes for < 1 hour", () => {
    const end = new Date("2026-08-28T10:30:00Z").toISOString();
    expect(formatDuration(start, end)).toBe("30 min");
  });

  it("returns duration in hours and minutes for >= 1 hour", () => {
    const end = new Date("2026-08-28T11:30:00Z").toISOString();
    expect(formatDuration(start, end)).toBe("1h 30m");
  });

  it("returns minimum 1 min for very short durations", () => {
    const almostSame = new Date("2026-08-28T10:00:00Z").toISOString();
    expect(formatDuration(start, almostSame)).toBe("1 min");
  });

  it("uses Date.now() as end when resolvedAt is null", () => {
    // Should return a positive duration (ongoing incident)
    const pastStart = new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString();
    const result = formatDuration(pastStart, null);
    expect(result).toMatch(/h|min/);
  });

  it("uses Date.now() as end when resolvedAt is undefined", () => {
    const pastStart = new Date(Date.now() - 45 * 60 * 1000).toISOString();
    const result = formatDuration(pastStart, undefined);
    expect(result).toMatch(/min|h/);
  });

  it("handles exactly 2 hours", () => {
    const end = new Date("2026-08-28T12:00:00Z").toISOString();
    expect(formatDuration(start, end)).toBe("2h 0m");
  });
});
