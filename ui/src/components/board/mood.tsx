import { useEffect, useRef, useState } from "react";
import { Button, Tooltip, TooltipTrigger } from "react-aria-components";
import { MoodFace } from "@/components/mood-face";
import { button } from "@/components/ui";
import { moods, outOfFive } from "@/lib/mood";
import { useBoard } from "./context";

const tip = "rounded-control border border-line bg-surface px-2 py-1 text-sm font-semibold text-ink shadow-float";

export function Mood() {
  const { board } = useBoard();
  const { stage } = board.retro;
  const { open, mine, average, count } = board.mood;
  if (open) return <CheckIn mine={mine} />;
  if (stage !== "group" && stage !== "discuss") return null;
  if (average && count) {
    return (
      <p className="flex min-h-11 items-center gap-2 text-sm">
        <MoodFace mood={Math.round(average)} className="size-6" />
        <span>
          <span className="font-semibold">Mood {outOfFive(average)} of 5</span> <span className="text-ink-soft">on average, from {count} check-ins</span>
        </span>
      </p>
    );
  }
  return mine ? <p className="flex min-h-11 items-center text-sm text-ink-soft">Fewer than three people checked in, so the mood stays private.</p> : null;
}

function CheckIn({ mine }: { mine?: number }) {
  const { run } = useBoard();
  const [changing, setChanging] = useState(false);
  const change = useRef<HTMLButtonElement>(null);
  const picker = useRef<HTMLDivElement>(null);
  const refocus = useRef(false);
  const picking = !mine || changing;

  // The pressed button leaves with its half of the line, and would take the
  // keyboard's place on the page with it.
  useEffect(() => {
    if (!refocus.current) return;
    refocus.current = false;
    (picking ? picker.current?.querySelector("button") : change.current)?.focus();
  }, [picking]);

  if (!picking) {
    return (
      <div className="flex min-h-11 items-center gap-2 text-sm">
        <MoodFace mood={mine} className="size-6" />
        <span className="text-ink-soft">You checked in as {moods[mine - 1].toLowerCase()}</span>
        <Button
          ref={change}
          onPress={() => {
            refocus.current = true;
            setChanging(true);
          }}
          className={`${button.quiet} underline`}
        >
          Change
        </Button>
      </div>
    );
  }
  return (
    <div ref={picker} role="group" aria-label="How are you feeling?" className="flex min-h-11 flex-wrap items-center gap-x-3 text-sm">
      <span className="font-semibold">How are you feeling?</span>
      <span className="flex">
        {moods.map((label, i) => (
          <TooltipTrigger key={label} delay={200}>
            <Button
              aria-label={`${label}, ${i + 1} of 5`}
              aria-pressed={mine === i + 1}
              onPress={async () => {
                refocus.current = true;
                if (await run("mood.set", { mood: i + 1 })) setChanging(false);
              }}
              className={`inline-flex size-11 items-center justify-center rounded-control transition-colors duration-150 hover:bg-blue-tint ${mine === i + 1 ? "bg-blue-tint" : ""}`}
            >
              <MoodFace mood={i + 1} />
            </Button>
            <Tooltip offset={6} className={tip}>
              {label}
            </Tooltip>
          </TooltipTrigger>
        ))}
      </span>
      <span className="text-ink-soft">Nobody sees your answer, only the average once three people have answered and notes are revealed.</span>
    </div>
  );
}
