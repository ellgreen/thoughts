import { Link } from "@tanstack/react-router";
import { Button, Dialog, DialogTrigger, Heading, Popover } from "react-aria-components";
import { popover } from "@/components/menu";
import type { Occurrence } from "@/lib/retro";

const ordinals = ["Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth"];
const states = { done: "done", open: "still open", carried: "carried over", dropped: "dropped" };

const thisYear = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });
const otherYear = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short", year: "numeric" });

function day(iso: string) {
  const date = new Date(iso);
  return (date.getFullYear() === new Date().getFullYear() ? thisYear : otherYear).format(date);
}

const nth = (before: number) => (ordinals[before - 1] ? `${ordinals[before - 1]} time` : `Came up ${before} times`);

export function CameUp({ list }: { list?: Occurrence[] }) {
  if (!list?.length) return null;
  return (
    <DialogTrigger>
      <Button className="min-h-11 text-sm font-medium text-ink-soft underline decoration-edge underline-offset-4 hover:text-ink">
        {nth(list.length)} since {day(list[list.length - 1].createdAt)}
      </Button>
      <Popover placement="bottom start" offset={2} className={popover}>
        <Dialog className="flex max-h-96 w-80 flex-col gap-3 overflow-y-auto p-4 outline-none">
          <Heading slot="title" className="font-bold">
            This came up before
          </Heading>
          <ul className="flex flex-col gap-3">
            {list.map((o) => (
              <li key={o.retroId} className="flex flex-col gap-1 border-t border-line pt-3">
                <span className="flex items-baseline justify-between gap-3">
                  <Link to="/retros/$retroId" params={{ retroId: o.retroId }} className="min-w-0 font-semibold break-words underline underline-offset-4">
                    {o.title}
                  </Link>
                  <span className="shrink-0 text-sm text-ink-soft">{day(o.createdAt)}</span>
                </span>
                {o.actions.map((a, i) => (
                  <span key={i} className="text-sm">
                    {a.what} <span className="text-ink-soft">({states[a.state]})</span>
                  </span>
                ))}
              </li>
            ))}
          </ul>
        </Dialog>
      </Popover>
    </DialogTrigger>
  );
}
