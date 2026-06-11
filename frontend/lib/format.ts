// Formatting helpers. Backend decimals arrive as strings; parsing is for
// display only.

export function num(value: string | number | undefined | null): number {
  if (value === undefined || value === null) return NaN;
  const n = typeof value === "number" ? value : parseFloat(value);
  return Number.isFinite(n) ? n : NaN;
}

const usdFmt = new Intl.NumberFormat("en-US", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

export function fmtUSD(value: string | number | undefined | null): string {
  const n = num(value);
  if (Number.isNaN(n)) return "—";
  return `$${usdFmt.format(n)}`;
}

/** Signed USD for PnL: always carries an explicit +/- for accessibility. */
export function fmtSignedUSD(
  value: string | number | undefined | null,
): string {
  const n = num(value);
  if (Number.isNaN(n)) return "—";
  const sign = n > 0 ? "+" : n < 0 ? "-" : "";
  return `${sign}$${usdFmt.format(Math.abs(n))}`;
}

export function fmtPct(
  value: string | number | undefined | null,
  signed = true,
): string {
  const n = num(value);
  if (Number.isNaN(n)) return "—";
  const sign = signed && n > 0 ? "+" : "";
  return `${sign}${n.toFixed(2)}%`;
}

/** Price with sensible precision for the magnitude. */
export function fmtPrice(value: string | number | undefined | null): string {
  const n = num(value);
  if (Number.isNaN(n)) return "—";
  const digits = n >= 1000 ? 1 : n >= 100 ? 2 : n >= 1 ? 3 : 6;
  return new Intl.NumberFormat("en-US", {
    minimumFractionDigits: 0,
    maximumFractionDigits: digits,
  }).format(n);
}

export function fmtQty(value: string | number | undefined | null): string {
  const n = num(value);
  if (Number.isNaN(n)) return "—";
  return new Intl.NumberFormat("en-US", {
    maximumFractionDigits: 6,
  }).format(n);
}

export function fmtTime(iso: string | undefined | null): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  return d.toLocaleString(undefined, {
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function fmtClock(date: Date | string | undefined | null): string {
  if (!date) return "—";
  const d = typeof date === "string" ? new Date(date) : date;
  if (Number.isNaN(d.getTime())) return "—";
  return d.toLocaleTimeString(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

/** Tailwind class for PnL coloring. */
export function pnlClass(value: string | number | undefined | null): string {
  const n = num(value);
  if (Number.isNaN(n) || n === 0) return "text-muted-foreground";
  return n > 0 ? "text-profit" : "text-loss";
}
