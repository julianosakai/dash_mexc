import { PositionDetailView } from "@/components/dashboard/position-detail-view";

export default async function PositionDetailPage({
  params,
  searchParams,
}: {
  params: Promise<{ accountId: string; symbol: string }>;
  searchParams: Promise<{ positionId?: string }>;
}) {
  const { accountId, symbol } = await params;
  const { positionId } = await searchParams;
  return (
    <PositionDetailView
      accountId={decodeURIComponent(accountId)}
      symbol={decodeURIComponent(symbol)}
      positionId={positionId}
    />
  );
}
