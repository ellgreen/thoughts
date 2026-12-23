import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Button } from "react-aria-components";
import { button } from "@/components/ui";
import { messageOf } from "@/lib/api";
import { meQuery, startDemo, type Demo } from "@/lib/session";

const RUN_IT = "https://github.com/pressbed/thoughts#run-it";
const clock = new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit" });

export function DemoStart() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [problem, setProblem] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function start() {
    setBusy(true);
    setProblem(null);
    try {
      const me = await startDemo();
      queryClient.setQueryData(meQuery.queryKey, me);
      await navigate({ to: "/retros/$retroId", params: { retroId: me.demo!.retroId }, replace: true });
    } catch (e) {
      setProblem(messageOf(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="flex flex-col gap-4 rounded-panel border border-line bg-surface p-6 sm:p-7">
      <h2 className="text-xl font-bold">Try a retro with Priya, Sam and Jo</h2>
      <p>They're simulated. They write, group and vote while you do, so you can see how it feels with a team. The retro is yours alone.</p>
      {problem && (
        <p role="alert" className="rounded-control bg-alert px-3 py-2 text-sm font-semibold">
          {problem}
        </p>
      )}
      <Button onPress={start} isDisabled={busy} autoFocus className={button.solid}>
        {busy ? "Starting…" : "Start the demo"}
      </Button>
      <a href={RUN_IT} className="text-sm font-semibold underline-offset-4 hover:underline">
        Or run your own
      </a>
    </div>
  );
}

export function DemoLine({ demo }: { demo: Demo }) {
  return (
    <aside
      data-footer
      aria-label="About this demo"
      className="fixed inset-x-0 bottom-0 z-30 flex h-(--footer) items-center justify-center gap-x-3 border-t border-line bg-paper px-4 text-sm whitespace-nowrap text-ink-soft"
    >
      <span className="truncate">Demo with simulated teammates. It's cleared at {clock.format(new Date(demo.clearsAt))}, or when you leave after that.</span>
      <a href={RUN_IT} className="font-semibold text-ink underline underline-offset-4">
        Run your own
      </a>
    </aside>
  );
}
