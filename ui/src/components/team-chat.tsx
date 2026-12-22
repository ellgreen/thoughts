import { useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Button, Input, Label, Text, TextField } from "react-aria-components";
import { useToast } from "@/components/toast";
import { button, input } from "@/components/ui";
import { api, messageOf } from "@/lib/api";
import { chatName, teamQuery, type ChatKind } from "@/lib/retro";

type Props = { slug: string; chat: { kind: ChatKind } | null };

export function TeamChat({ slug, chat }: Props) {
  return (
    <section className="flex flex-col gap-3 border-t border-line pt-6" aria-labelledby="team-chat">
      <h2 id="team-chat" className="text-xl font-bold">
        {chat ? `Connected to ${chatName(chat.kind)}` : "Post to Slack or Teams"}
      </h2>
      {chat ? <Connected slug={slug} name={chatName(chat.kind)} /> : <Connect slug={slug} />}
    </section>
  );
}

function useChatRequest(slug: string) {
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);

  async function request(method: string, path = "", body?: unknown) {
    setBusy(true);
    setProblem(null);
    try {
      await api(`/api/teams/${encodeURIComponent(slug)}/chat${path}`, { method, body });
      await queryClient.invalidateQueries({ queryKey: teamQuery(slug).queryKey });
      return true;
    } catch (e) {
      setProblem(messageOf(e));
      return false;
    } finally {
      setBusy(false);
    }
  }
  return { busy, problem, request };
}

function Problem({ children }: { children: string | null }) {
  return children ? (
    <p role="alert" className="rounded-control bg-alert px-3 py-2 font-semibold">
      {children}
    </p>
  ) : null;
}

function Connected({ slug, name }: { slug: string; name: string }) {
  const { busy, problem, request } = useChatRequest(slug);
  const toast = useToast();
  return (
    <>
      <p className="max-w-[60ch] text-ink-soft">You can post a retro's actions while you're discussing. The channel also gets a reminder the day before an action is due.</p>
      <Problem>{problem}</Problem>
      <div className="flex flex-wrap gap-2">
        <Button isDisabled={busy} className={button.line} onPress={async () => (await request("POST", "/test")) && toast(`Test sent to ${name}`)}>
          Send a test
        </Button>
        <Button isDisabled={busy} className={button.quiet} onPress={() => request("DELETE")}>
          Disconnect
        </Button>
      </div>
    </>
  );
}

function Connect({ slug }: { slug: string }) {
  const { busy, problem, request } = useChatRequest(slug);
  const [url, setURL] = useState("");

  function submit(e: FormEvent) {
    e.preventDefault();
    request("PUT", "", { url });
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-3">
      <TextField value={url} onChange={setURL} isRequired autoComplete="off" className="flex flex-col gap-1">
        <Label className="font-bold">Webhook address</Label>
        <Input className={input} spellCheck={false} />
        <Text slot="description" className="max-w-[60ch] text-sm text-ink-soft">
          Make an incoming webhook in Slack, or in the Workflows app in Teams, and paste it here. Only actions are posted, never notes.
        </Text>
      </TextField>
      <Problem>{problem}</Problem>
      <Button type="submit" isDisabled={busy} className={`${button.line} self-start`}>
        Connect
      </Button>
    </form>
  );
}
