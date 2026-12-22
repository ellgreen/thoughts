import { Link } from "@tanstack/react-router";
import type { RetroSummary, Stage } from "@/lib/retro";
import { stages } from "@/lib/retro";
import { formatStart, isAhead } from "@/lib/start";

const dateFormat = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short", year: "numeric" });
const DAY = 24 * 60 * 60 * 1000;

function when(iso: string) {
  const then = new Date(iso);
  const days = Math.round((new Date().setHours(0, 0, 0, 0) - new Date(then).setHours(0, 0, 0, 0)) / DAY);
  return days === 0 ? "today" : days === 1 ? "yesterday" : dateFormat.format(then);
}

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

function StageGlyph({ stage }: { stage: Stage }) {
  const at = stages.findIndex((s) => s.id === stage);
  return (
    <span className="flex gap-0.5" aria-hidden="true">
      {stages.map((s, i) => (
        <span key={s.id} className={`size-2 rounded-stamp ${i <= at ? "bg-ink-soft" : "border border-edge"}`} />
      ))}
    </span>
  );
}

function Row({ retro: r }: { retro: RetroSummary }) {
  const ahead = r.stage === "reflect" && isAhead(r.startsAt);
  const live = r.stage !== "discuss";
  const stage = stages.find((s) => s.id === r.stage)?.label;
  const meta = [
    ahead && `Starts ${formatStart(r.startsAt)}`,
    r.tags.map((t) => `#${t}`).join(" "),
    count(r.notes, "thought", "thoughts") + (ahead ? " waiting" : ""),
    r.actions > 0 && `${r.actionsDone} of ${count(r.actions, "action", "actions")} done`,
    !ahead && when(r.startsAt || r.createdAt),
  ].filter(Boolean);

  return (
    <li className="border-b border-line">
      <Link
        to="/retros/$retroId"
        params={{ retroId: r.id }}
        viewTransition
        className="group flex items-center gap-4 py-4 "
      >
        <span className="flex min-w-0 flex-1 flex-col gap-1">
          <span className="text-xl leading-tight font-bold">
            <span className="underline-offset-4 group-hover:underline" style={{ viewTransitionName: `retro-${r.id}` }}>
              {r.title}
            </span>
          </span>
          <span className="text-sm text-ink-soft">{meta.join(" · ")}</span>
        </span>
        <span className="flex shrink-0 items-center gap-2 text-sm font-semibold">
          <span className={live ? "" : "sr-only"}>{stage}</span>
          <StageGlyph stage={r.stage} />
        </span>
      </Link>
    </li>
  );
}

function Section({ label, retros }: { label: string; retros: RetroSummary[] }) {
  if (retros.length === 0) return null;
  return (
    <section className="flex flex-col" aria-label={label}>
      <h2 className="border-b border-line pb-2 text-sm font-semibold text-ink-soft">{label}</h2>
      <ol className="flex flex-col">
        {retros.map((r) => (
          <Row key={r.id} retro={r} />
        ))}
      </ol>
    </section>
  );
}

export function RetroList({ retros }: { retros: RetroSummary[] }) {
  return (
    <div className="flex flex-col gap-8">
      <Section label="In progress" retros={retros.filter((r) => r.stage !== "discuss")} />
      <Section label="Earlier" retros={retros.filter((r) => r.stage === "discuss")} />
    </div>
  );
}
