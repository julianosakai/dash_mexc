import { Badge } from "@/components/ui/badge";

export function AccountHealthBadge({
  enabled,
  errorCount,
  riskLevel,
}: {
  enabled: boolean;
  errorCount: number;
  riskLevel?: string;
}) {
  if (!enabled) {
    return <Badge variant="muted">off</Badge>;
  }
  if (errorCount > 0) {
    return <Badge variant="warning">{errorCount} erro(s)</Badge>;
  }
  switch (riskLevel) {
    case "HIGH":
      return <Badge variant="loss">risco alto</Badge>;
    case "MEDIUM":
      return <Badge variant="warning">risco médio</Badge>;
    default:
      return <Badge variant="profit">ok</Badge>;
  }
}
