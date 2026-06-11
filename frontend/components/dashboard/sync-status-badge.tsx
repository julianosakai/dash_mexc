"use client";

import { cn } from "@/lib/utils";
import { fmtClock } from "@/lib/format";

export function SyncStatusBadge({
  lastSync,
  isFetching,
}: {
  lastSync?: string;
  isFetching: boolean;
}) {
  const stale =
    lastSync !== undefined &&
    Date.now() - new Date(lastSync).getTime() > 90_000;
  return (
    <div
      className="flex items-center gap-1.5 text-xs text-muted-foreground"
      data-testid="sync-status"
    >
      <span
        className={cn(
          "h-2 w-2 rounded-full",
          isFetching
            ? "animate-pulse bg-yellow-400"
            : stale
              ? "bg-loss"
              : "bg-profit",
        )}
        aria-hidden
      />
      <span>
        Sync: <span className="tabular-nums">{fmtClock(lastSync)}</span>
        {stale ? " (desatualizado)" : ""}
      </span>
    </div>
  );
}
