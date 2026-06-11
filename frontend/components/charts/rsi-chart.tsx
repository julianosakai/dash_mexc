"use client";

import { useMemo } from "react";
import {
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import type { ChartPoint } from "@/lib/types";
import { num } from "@/lib/format";

export function RsiChart({
  points,
  height = 96,
  width,
}: {
  points: ChartPoint[];
  height?: number;
  width?: number;
}) {
  const rows = useMemo(
    () =>
      points.map((p) => ({
        time: p.time,
        rsi: p.rsi14 !== undefined ? num(p.rsi14) : undefined,
      })),
    [points],
  );

  if (rows.length === 0) return null;

  const chart = (
    <LineChart
      data={rows}
      width={width}
      height={width ? height : undefined}
      margin={{ top: 4, right: 8, bottom: 0, left: 0 }}
    >
      <XAxis dataKey="time" hide type="number" domain={["dataMin", "dataMax"]} />
      <YAxis
        domain={[0, 100]}
        ticks={[30, 70]}
        orientation="right"
        width={70}
        tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
        tickLine={false}
        axisLine={false}
      />
      <Tooltip
        formatter={(value) => [
          typeof value === "number" ? value.toFixed(2) : String(value),
          "RSI 14",
        ]}
        labelFormatter={(t: number) =>
          new Date(t).toLocaleString(undefined, {
            day: "2-digit",
            month: "short",
            hour: "2-digit",
            minute: "2-digit",
          })
        }
        contentStyle={{
          background: "var(--popover)",
          border: "1px solid var(--border)",
          borderRadius: 6,
          fontSize: 11,
        }}
      />
      <ReferenceLine y={70} stroke="var(--loss)" strokeDasharray="3 3" />
      <ReferenceLine y={30} stroke="var(--profit)" strokeDasharray="3 3" />
      <Line
        name="RSI 14"
        type="monotone"
        dataKey="rsi"
        stroke="#38bdf8"
        strokeWidth={1.2}
        dot={false}
        isAnimationActive={false}
        connectNulls
      />
    </LineChart>
  );

  if (width) return chart;
  return (
    <ResponsiveContainer width="100%" height={height}>
      {chart}
    </ResponsiveContainer>
  );
}
