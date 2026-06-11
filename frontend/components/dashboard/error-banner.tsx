"use client";

import { useState } from "react";
import { AlertTriangle, X } from "lucide-react";

export interface AccountError {
  accountId: string;
  message: string;
}

export function ErrorBanner({ errors }: { errors: AccountError[] }) {
  const [dismissed, setDismissed] = useState(false);
  if (errors.length === 0 || dismissed) return null;
  return (
    <div
      role="alert"
      className="flex items-start gap-2 rounded-md border border-yellow-600/40 bg-yellow-500/10 px-3 py-2 text-xs text-yellow-200"
    >
      <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-yellow-400" />
      <div className="flex-1 space-y-0.5">
        {errors.map((e, i) => (
          <div key={`${e.accountId}-${i}`}>
            <span className="font-semibold">{e.accountId}:</span> {e.message}
          </div>
        ))}
      </div>
      <button
        type="button"
        aria-label="Fechar avisos"
        onClick={() => setDismissed(true)}
        className="rounded p-0.5 hover:bg-yellow-500/20 cursor-pointer"
      >
        <X className="h-3.5 w-3.5" />
      </button>
    </div>
  );
}
