"use client";

import { useMemo } from "react";
import {
  CartesianGrid,
  ComposedChart,
  Line,
  ReferenceDot,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import type { ChartPoint } from "@/lib/types";
import { fmtPrice, num } from "@/lib/format";

export interface PositionChartProps {
  points: ChartPoint[];
  entryPrice?: string;
  stopLossPrice?: string;
  takeProfitPrice?: string;
  exitPrice?: string;
  currentPrice?: string;
  openTime?: string;
  closeTime?: string;
  showEMA?: boolean;
  height?: number;
  /** Fixed width disables the responsive container (used in tests). */
  width?: number;
}

interface Row {
  time: number;
  close: number;
  ema20?: number;
  ema50?: number;
}

function timeFormatter(rangeMs: number) {
  return (t: number) => {
    const d = new Date(t);
    if (rangeMs > 3 * 24 * 60 * 60 * 1000) {
      return d.toLocaleDateString(undefined, { day: "2-digit", month: "short" });
    }
    return d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
  };
}

function ChartTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: Array<{ name?: string; value?: number; color?: string }>;
  label?: number;
}) {
  if (!active || !payload?.length) return null;
  return (
    <div className="rounded-md border bg-popover px-2.5 py-1.5 text-xs shadow-md">
      <div className="mb-1 text-muted-foreground">
        {label
          ? new Date(label).toLocaleString(undefined, {
              day: "2-digit",
              month: "short",
              hour: "2-digit",
              minute: "2-digit",
            })
          : null}
      </div>
      {payload.map((entry) => (
        <div key={entry.name} className="flex items-center justify-between gap-4">
          <span style={{ color: entry.color }}>{entry.name}</span>
          <span className="font-medium tabular-nums">
            {fmtPrice(entry.value)}
          </span>
        </div>
      ))}
    </div>
  );
}

export function PositionChart({
  points,
  entryPrice,
  stopLossPrice,
  takeProfitPrice,
  exitPrice,
  openTime,
  closeTime,
  showEMA = true,
  height = 320,
  width,
}: PositionChartProps) {
  const rows = useMemo<Row[]>(
    () =>
      points.map((p) => ({
        time: p.time,
        close: num(p.close),
        ema20: p.ema20 !== undefined ? num(p.ema20) : undefined,
        ema50: p.ema50 !== undefined ? num(p.ema50) : undefined,
      })),
    [points],
  );

  const entry = num(entryPrice);
  const sl = num(stopLossPrice);
  const tp = num(takeProfitPrice);
  const exit = num(exitPrice);

  const [yMin, yMax] = useMemo(() => {
    const values: number[] = [];
    for (const p of points) {
      values.push(num(p.low), num(p.high));
    }
    for (const lvl of [entry, sl, tp, exit]) {
      if (!Number.isNaN(lvl)) values.push(lvl);
    }
    const clean = values.filter((v) => !Number.isNaN(v));
    if (clean.length === 0) return [0, 1];
    const lo = Math.min(...clean);
    const hi = Math.max(...clean);
    const pad = (hi - lo || hi * 0.01 || 1) * 0.04;
    return [lo - pad, hi + pad];
  }, [points, entry, sl, tp, exit]);

  if (rows.length === 0) {
    return (
      <div className="flex h-40 items-center justify-center text-sm text-muted-foreground">
        Sem dados de candles para este período.
      </div>
    );
  }

  const firstT = rows[0].time;
  const lastT = rows[rows.length - 1].time;
  const fmtX = timeFormatter(lastT - firstT);

  const nearestTime = (iso?: string): number | undefined => {
    if (!iso) return undefined;
    const target = new Date(iso).getTime();
    if (Number.isNaN(target) || target < firstT || target > lastT) {
      return undefined;
    }
    let best = rows[0].time;
    let bestDist = Math.abs(rows[0].time - target);
    for (const r of rows) {
      const dist = Math.abs(r.time - target);
      if (dist < bestDist) {
        best = r.time;
        bestDist = dist;
      }
    }
    return best;
  };

  const entryDotX = nearestTime(openTime);
  const exitDotX = nearestTime(closeTime);

  const chart = (
    <ComposedChart
      data={rows}
      width={width}
      height={width ? height : undefined}
      margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
    >
      <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
      <XAxis
        dataKey="time"
        type="number"
        domain={[firstT, lastT]}
        tickFormatter={fmtX}
        tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
        tickLine={false}
        axisLine={{ stroke: "var(--border)" }}
        minTickGap={48}
      />
      <YAxis
        domain={[yMin, yMax]}
        orientation="right"
        width={70}
        tickFormatter={(v: number) => fmtPrice(v)}
        tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
        tickLine={false}
        axisLine={false}
      />
      <Tooltip content={<ChartTooltip />} />
      <Line
        name="Close"
        type="monotone"
        dataKey="close"
        stroke="var(--foreground)"
        strokeWidth={1.5}
        dot={false}
        isAnimationActive={false}
      />
      {showEMA ? (
        <Line
          name="EMA20"
          type="monotone"
          dataKey="ema20"
          stroke="#f59e0b"
          strokeWidth={1}
          dot={false}
          isAnimationActive={false}
          connectNulls
        />
      ) : null}
      {showEMA ? (
        <Line
          name="EMA50"
          type="monotone"
          dataKey="ema50"
          stroke="#8b5cf6"
          strokeWidth={1}
          dot={false}
          isAnimationActive={false}
          connectNulls
        />
      ) : null}
      {!Number.isNaN(entry) ? (
        <ReferenceLine
          y={entry}
          stroke="var(--chart-entry)"
          strokeDasharray="4 4"
          label={{
            value: `Entry ${fmtPrice(entry)}`,
            position: "insideBottomLeft",
            fill: "var(--chart-entry)",
            fontSize: 10,
          }}
        />
      ) : null}
      {!Number.isNaN(sl) ? (
        <ReferenceLine
          y={sl}
          stroke="var(--chart-sl)"
          strokeDasharray="4 4"
          label={{
            value: `SL ${fmtPrice(sl)}`,
            position: "insideTopLeft",
            fill: "var(--chart-sl)",
            fontSize: 10,
          }}
        />
      ) : null}
      {!Number.isNaN(tp) ? (
        <ReferenceLine
          y={tp}
          stroke="var(--chart-tp)"
          strokeDasharray="4 4"
          label={{
            value: `TP ${fmtPrice(tp)}`,
            position: "insideTopLeft",
            fill: "var(--chart-tp)",
            fontSize: 10,
          }}
        />
      ) : null}
      {!Number.isNaN(exit) ? (
        <ReferenceLine
          y={exit}
          stroke="var(--chart-exit)"
          strokeDasharray="2 4"
          label={{
            value: `Exit ${fmtPrice(exit)}`,
            position: "insideBottomLeft",
            fill: "var(--chart-exit)",
            fontSize: 10,
          }}
        />
      ) : null}
      {entryDotX !== undefined && !Number.isNaN(entry) ? (
        <ReferenceDot
          x={entryDotX}
          y={entry}
          r={4}
          fill="var(--chart-entry)"
          stroke="var(--background)"
        />
      ) : null}
      {exitDotX !== undefined && !Number.isNaN(exit) ? (
        <ReferenceDot
          x={exitDotX}
          y={exit}
          r={4}
          fill="var(--chart-exit)"
          stroke="var(--background)"
        />
      ) : null}
    </ComposedChart>
  );

  if (width) {
    return chart;
  }
  return (
    <ResponsiveContainer width="100%" height={height}>
      {chart}
    </ResponsiveContainer>
  );
}
