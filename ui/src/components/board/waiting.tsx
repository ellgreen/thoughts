import { useEffect, useState } from "react";
import { formatStart, isAhead } from "@/lib/start";
import { useBoard } from "./context";

// setTimeout overflows past 2^31 ms and fires at once, so a start weeks away
// is waited for in shorter hops.
const HOP = 60 * 60 * 1000;

function useAhead(startsAt: string, offset: number) {
  const [now, setNow] = useState(() => Date.now());
  const left = startsAt ? Date.parse(startsAt) - (now + offset) : 0;
  useEffect(() => {
    if (left <= 0) return;
    const t = window.setTimeout(() => setNow(Date.now()), Math.min(left + 50, HOP));
    return () => window.clearTimeout(t);
  }, [left]);
  return isAhead(startsAt, now + offset);
}

export function Waiting() {
  const { board } = useBoard();
  const { stage, startsAt } = board.retro;
  const ahead = useAhead(startsAt, board.clockOffset ?? 0);
  if (stage !== "reflect" || !ahead) return null;
  const n = board.groups.reduce((sum, g) => sum + g.notes.length, 0);
  return (
    <p className="flex min-h-11 flex-wrap items-center gap-x-2 text-sm">
      <span className="font-semibold">Starts {formatStart(startsAt)}</span>
      <span className="text-ink-soft">
        {n === 0 ? "No thoughts yet." : `${n} ${n === 1 ? "thought" : "thoughts"} waiting.`} Write yours whenever suits you.
      </span>
    </p>
  );
}
