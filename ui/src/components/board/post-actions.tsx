import { useState } from "react";
import { Button } from "react-aria-components";
import { useToast } from "@/components/toast";
import { button } from "@/components/ui";
import { chatName, type Board } from "@/lib/retro";
import { useBoard } from "./context";

const time = new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit" });
const date = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });

function when(iso: string) {
  const at = new Date(iso);
  const today = at.toDateString() === new Date().toDateString();
  return `${today ? "today" : date.format(at)} at ${time.format(at)}`;
}

export function PostActions({ chat }: { chat: NonNullable<Board["chat"]> }) {
  const { run } = useBoard();
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const name = chatName(chat.kind);

  async function post() {
    setBusy(true);
    if (await run("actions.post", { postedAt: chat.postedAt ?? "" })) toast(`Posted to ${name}`);
    setBusy(false);
  }

  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <Button onPress={post} isDisabled={busy} className={chat.postedAt ? `${button.quiet} -ml-3` : button.line}>
        {busy ? "Posting…" : chat.postedAt ? "Post again" : `Post to ${name}`}
      </Button>
      {chat.postedAt && (
        <span className="text-sm text-ink-soft">
          Posted to {name} {when(chat.postedAt)}
        </span>
      )}
    </div>
  );
}
