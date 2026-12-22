import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute, notFound } from "@tanstack/react-router";
import { Wordmark } from "@/components/brand";
import { SummaryPage } from "@/components/summary";
import { ThemeToggle } from "@/components/theme-toggle";
import { ApiError } from "@/lib/api";
import { sharedSummaryQuery } from "@/lib/summary";

export const Route = createFileRoute("/s/$token")({
  loader: async ({ context, params }) => {
    try {
      return await context.queryClient.ensureQueryData(sharedSummaryQuery(params.token));
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) throw notFound();
      throw e;
    }
  },
  notFoundComponent: LinkOff,
  component: SharedSummary,
});

function SharedSummary() {
  const { token } = Route.useParams();
  const { data } = useSuspenseQuery(sharedSummaryQuery(token));
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-3xl flex-col gap-12 px-4 py-10 sm:px-6">
      <ThemeToggle className="absolute top-3 right-3 sm:right-5 print:hidden" />
      <main className="flex-1">
        <SummaryPage summary={data} />
      </main>
      <footer className="border-t border-line pt-4 text-sm text-ink-soft">
        <a href="https://github.com/ellgreen/thoughts" rel="noreferrer" className="underline underline-offset-4">
          Made with thoughts
        </a>
      </footer>
    </div>
  );
}

function LinkOff() {
  return (
    <main className="mx-auto flex min-h-dvh max-w-2xl flex-col gap-6 px-4 py-10">
      <Wordmark />
      <h1 className="font-display text-4xl leading-tight">This link isn't on</h1>
      <p className="text-lg">It may have been turned off or replaced. Ask whoever sent it for a new one.</p>
    </main>
  );
}
