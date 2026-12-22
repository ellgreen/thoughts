import { useRef, useState } from "react";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import { Button } from "react-aria-components";
import { Sheet } from "@/components/dialog";
import { SummaryPage } from "@/components/summary";
import { useToast } from "@/components/toast";
import { button, input } from "@/components/ui";
import { ApiError, messageOf } from "@/lib/api";
import { meQuery } from "@/lib/session";
import { shareSummary, stopSharing, summaryQuery, type RoomSummary } from "@/lib/summary";

export const Route = createFileRoute("/_signedin/retros/$retroId_/summary")({
  loader: async ({ context, params }) => {
    try {
      return await context.queryClient.fetchQuery(summaryQuery(params.retroId));
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) throw notFound();
      throw e;
    }
  },
  component: RetroSummary,
});

function RetroSummary() {
  const { retroId } = Route.useParams();
  const { data } = useSuspenseQuery(summaryQuery(retroId));
  const { data: me } = useSuspenseQuery(meQuery);
  const [sharing, setSharing] = useState(false);

  return (
    <main className="mx-auto flex w-full max-w-3xl flex-col gap-8 pb-12">
      <div className="flex flex-wrap items-center justify-between gap-3 print:hidden">
        <Link to="/retros/$retroId" params={{ retroId }} className="font-semibold text-ink-soft hover:underline">
          Back to the retro
        </Link>
        <div className="flex gap-2">
          <Button onPress={() => window.print()} className={button.quiet}>
            Print
          </Button>
          {!me?.demo && (
            <Button onPress={() => setSharing(true)} className={button.line}>
              Share
            </Button>
          )}
        </div>
      </div>
      <SummaryPage summary={data} />
      <Sheet isOpen={sharing} onOpenChange={setSharing} title="Share the summary">
        <Share summary={data} />
      </Sheet>
    </main>
  );
}

function Share({ summary }: { summary: RoomSummary }) {
  const queryClient = useQueryClient();
  const toast = useToast();
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const { retroId, shared } = summary;

  async function change(to: () => Promise<string>, on: boolean) {
    setBusy(true);
    try {
      setLink(await to());
      queryClient.setQueryData(summaryQuery(retroId).queryKey, (s) => s && { ...s, shared: on });
    } catch (e) {
      toast(messageOf(e), { tone: "problem" });
    } finally {
      setBusy(false);
    }
  }

  const make = () => change(() => shareSummary(retroId), true);
  const stop = () =>
    change(async () => {
      await stopSharing(retroId);
      return "";
    }, false);

  // The clipboard only exists over HTTPS, and thoughts is often run without.
  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      toast("Link copied");
    } catch {
      field.current?.select();
      toast("The browser wouldn't copy it. The link is selected, so copy it from there.");
    }
  }

  return (
    <div className="flex flex-col gap-5">
      <p>
        Anyone with the link can read this page without signing in: the title, recap, group names, votes and actions with who's doing them. Notes and who wrote them stay in the
        retro. Groups without a name are left out.
      </p>
      {link ? (
        <>
          <div className="flex gap-2">
            <input ref={field} readOnly value={link} aria-label="Link to the summary" onFocus={(e) => e.currentTarget.select()} className={`${input} min-w-0 flex-1`} />
            <Button onPress={copy} className={button.solid}>
              Copy
            </Button>
          </div>
          <p className="text-sm text-ink-soft">Copy it now. It can't be shown again, only replaced.</p>
        </>
      ) : shared ? (
        <p className="text-ink-soft">A link is on. It was shown when it was made. If nobody has it, make a new one and the old one stops working.</p>
      ) : null}
      <div className="flex flex-wrap gap-2">
        {!shared && (
          <Button onPress={make} isDisabled={busy} className={button.solid}>
            Make a link
          </Button>
        )}
        {shared && !link && (
          <Button onPress={make} isDisabled={busy} className={button.line}>
            Make a new link
          </Button>
        )}
        {shared && (
          <Button onPress={stop} isDisabled={busy} className={button.quiet}>
            Turn the link off
          </Button>
        )}
      </div>
    </div>
  );
}
