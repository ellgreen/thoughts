import { Stamps } from "@/components/board/columns";
import { formatDueOn } from "@/lib/retro";
import type { Summary } from "@/lib/summary";

const dateFormat = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "long", year: "numeric" });

export function SummaryPage({ summary: s }: { summary: Summary }) {
  return (
    <article className="flex flex-col gap-9">
      <header className="flex flex-col gap-2">
        <h1 className="font-display text-5xl leading-none break-words">{s.title}</h1>
        <p className="text-ink-soft">{dateFormat.format(new Date(s.date))}</p>
      </header>

      {s.recap && <p className="max-w-[65ch] text-lg leading-relaxed whitespace-pre-line">{s.recap}</p>}

      <section className="flex flex-col gap-1" aria-labelledby="topics">
        <h2 id="topics" className="text-xl font-bold">
          What came up
        </h2>
        {s.topics.length === 0 && s.unnamed === 0 && <p className="text-ink-soft">Nothing got a vote this time.</p>}
        <ol className="flex flex-col">
          {s.topics.map((t, i) => (
            <li key={i} className="flex break-inside-avoid items-center gap-4 border-b border-line py-3">
              <span className="w-8 shrink-0 font-display text-3xl leading-none" aria-hidden="true">
                {i + 1}
              </span>
              <span className="min-w-0 flex-1 text-lg font-semibold break-words">{t.title}</span>
              <Stamps count={Math.min(t.votes, 8)} size={20} />
              <span className="w-16 shrink-0 text-right text-sm font-semibold text-ink-soft">
                {t.votes} {t.votes === 1 ? "vote" : "votes"}
              </span>
            </li>
          ))}
        </ol>
        {s.unnamed > 0 && (
          <p className="pt-2 text-sm text-ink-soft">
            {s.unnamed === 1 ? "One group that got votes has no name, so it's" : `${s.unnamed} groups that got votes have no name, so they're`} not listed.
          </p>
        )}
      </section>

      <section className="flex flex-col gap-1" aria-labelledby="actions">
        <h2 id="actions" className="text-xl font-bold">
          What we'll do
        </h2>
        {s.actions.length === 0 && <p className="text-ink-soft">No actions came out of this one.</p>}
        <ul className="flex flex-col">
          {s.actions.map((a, i) => (
            <li key={i} className="flex break-inside-avoid flex-wrap items-baseline justify-between gap-x-6 border-b border-line py-3">
              <span className="min-w-0 flex-[1_1_20rem] text-lg font-semibold break-words">{a.what}</span>
              <span className="text-ink-soft">{[a.who, a.done ? "done" : a.dueOn && `by ${formatDueOn(a.dueOn)}`].filter(Boolean).join(", ")}</span>
            </li>
          ))}
        </ul>
      </section>
    </article>
  );
}
