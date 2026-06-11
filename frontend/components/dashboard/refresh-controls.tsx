"use client";

import { RefreshCw } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/select";
import { cn } from "@/lib/utils";

export type RefreshInterval = 15000 | 30000 | 60000 | 0;

export function RefreshControls({
  interval,
  onIntervalChange,
  onRefresh,
  isFetching,
}: {
  interval: RefreshInterval;
  onIntervalChange: (i: RefreshInterval) => void;
  onRefresh: () => void;
  isFetching: boolean;
}) {
  return (
    <div className="flex items-center gap-1.5">
      <Select
        aria-label="Intervalo de auto-refresh"
        value={String(interval)}
        onChange={(e) =>
          onIntervalChange(Number(e.target.value) as RefreshInterval)
        }
      >
        <option value="15000">15s</option>
        <option value="30000">30s</option>
        <option value="60000">60s</option>
        <option value="0">off</option>
      </Select>
      <Button
        variant="outline"
        size="sm"
        onClick={onRefresh}
        aria-label="Atualizar agora"
      >
        <RefreshCw className={cn("h-3.5 w-3.5", isFetching && "animate-spin")} />
        Refresh
      </Button>
    </div>
  );
}
