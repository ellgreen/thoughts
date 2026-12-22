import { useNavigate } from "@tanstack/react-router";
import { Button, Tooltip, TooltipTrigger } from "react-aria-components";
import { outOfFive } from "@/lib/mood";
import type { RetroMood } from "@/lib/retro";

const dateFormat = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short", year: "numeric" });
const y = (average: number) => ((5 - average) / 4) * 100;

export function MoodTrend({ moods }: { moods: RetroMood[] }) {
  const navigate = useNavigate();
  if (moods.length < 2) return null;
  const x = (i: number) => (i / (moods.length - 1)) * 100;
  const last = moods[moods.length - 1];

  return (
    <section className="flex flex-col gap-3 rounded-panel border border-line bg-surface p-5" aria-labelledby="mood-trend">
      <div>
        <h2 id="mood-trend" className="text-xl font-bold">
          Mood
        </h2>
        <p className="text-sm text-ink-soft">The average check-in at each retro, out of 5. Retros where fewer than three people checked in are left out.</p>
      </div>
      <div className="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-4 py-3 text-sm">
        <div className="relative w-3 text-ink-soft tabular-nums" aria-hidden="true">
          {[5, 3, 1].map((n) => (
            <span key={n} className="absolute right-0 -translate-y-1/2" style={{ top: `${y(n)}%` }}>
              {n}
            </span>
          ))}
        </div>
        <div className="relative mx-2 h-24">
          {[5, 3, 1].map((n) => (
            <span key={n} aria-hidden="true" className="absolute -inset-x-2 h-px bg-line" style={{ top: `${y(n)}%` }} />
          ))}
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" className="absolute inset-0 size-full overflow-visible fill-none stroke-blue" aria-hidden="true">
            <polyline points={moods.map((m, i) => `${x(i)},${y(m.average)}`).join(" ")} strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" vectorEffect="non-scaling-stroke" />
          </svg>
          {moods.map((m, i) => (
            <TooltipTrigger key={m.retroId} delay={0} closeDelay={0}>
              <Button
                aria-label={`${m.title}, ${outOfFive(m.average)} of 5`}
                onPress={() => navigate({ to: "/retros/$retroId", params: { retroId: m.retroId } })}
                className="group absolute flex size-7 -translate-1/2 items-center justify-center rounded-stamp"
                style={{ left: `${x(i)}%`, top: `${y(m.average)}%` }}
              >
                <span className="size-2.5 rounded-stamp bg-blue ring-2 ring-surface transition-transform duration-150 group-hover:scale-130" />
              </Button>
              <Tooltip offset={4} className="flex flex-col rounded-control border border-line bg-surface px-3 py-2 text-sm text-ink shadow-float">
                <span className="font-bold">{outOfFive(m.average)} of 5</span>
                <span>{m.title}</span>
                <span className="text-ink-soft">
                  {dateFormat.format(new Date(m.at))}, {m.count} check-ins
                </span>
              </Tooltip>
            </TooltipTrigger>
          ))}
        </div>
        <div className="relative w-6 font-semibold tabular-nums" aria-hidden="true">
          <span className="absolute -translate-y-1/2" style={{ top: `${y(last.average)}%` }}>
            {outOfFive(last.average)}
          </span>
        </div>
      </div>
      <details className="text-sm">
        <summary className="cursor-pointer font-semibold underline-offset-4 hover:underline">Show as a table</summary>
        <table className="mt-2 w-full text-left">
          <thead>
            <tr className="text-ink-soft">
              <th className="py-1 font-semibold">Retro</th>
              <th className="py-1 font-semibold">Date</th>
              <th className="py-1 text-right font-semibold">Average</th>
              <th className="py-1 text-right font-semibold">Check-ins</th>
            </tr>
          </thead>
          <tbody>
            {moods.map((m) => (
              <tr key={m.retroId} className="border-t border-line">
                <td className="py-1">{m.title}</td>
                <td className="py-1">{dateFormat.format(new Date(m.at))}</td>
                <td className="py-1 text-right tabular-nums">{outOfFive(m.average)}</td>
                <td className="py-1 text-right tabular-nums">{m.count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </section>
  );
}
