import { SessionView } from "@/components/history/SessionView";

// One saved session is personal data fetched in the browser: there is
// nothing to prerender, so the route renders per request.
export const instant = false;

/** /history/attempt/12 (Writing) or /history/result/7 (the other papers). */
export default async function SessionPage({
  params,
}: {
  params: Promise<{ kind: string; id: string }>;
}) {
  const { kind, id } = await params;
  return (
    <SessionView
      kind={kind === "attempt" ? "attempt" : "result"}
      id={Number(id)}
    />
  );
}
