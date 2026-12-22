// A video while it is being made: what was asked, what is happening, the plan,
// and the questions only you can answer. It sits where the AI chat goes later.
import { Stop, Warning } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Api } from "../lib/api";
import type { Creation } from "../lib/creation";
import { ChainOfThought } from "./ChainOfThought";

const clock = (s: number) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;

function Question({ text }: { text: string }) {
  const [answer, setAnswer] = useState("");
  const [sent, setSent] = useState(false);
  const send = (value: string) => {
    setSent(true);
    void Api.AnswerCreate(value.trim());
  };
  return (
    <form
      className="build-ask"
      role="alert"
      onSubmit={(e) => {
        e.preventDefault();
        if (answer.trim()) send(answer);
      }}
    >
      <p>{text}</p>
      <Input
        autoFocus
        value={answer}
        disabled={sent}
        placeholder="https://…"
        aria-label="Link to the article"
        onChange={(e) => setAnswer(e.target.value)}
      />
      <div>
        <Button type="submit" size="sm" disabled={sent || !answer.trim()}>
          Use this link
        </Button>
        <Button type="button" size="sm" variant="ghost" disabled={sent} onClick={() => send("")}>
          Skip
        </Button>
        <small>Goes on without it after 10 minutes.</small>
      </div>
    </form>
  );
}

export default function BuildPanel({
  creation: c,
  onSeek,
}: {
  creation: Creation;
  onSeek?: (time: number) => void;
}) {
  const view = useRef<HTMLDivElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: follow the newest step
  useEffect(() => {
    view.current?.scrollTo({ top: view.current.scrollHeight });
  }, [c.steps, c.question, c.plan]);
  return (
    <section className="chat build" aria-label="Making the video">
      <div className="chat-view" ref={view}>
        <div className="chat-user">{c.request}</div>
        <div className="chat-ai">
          {c.script && (
            <details className="build-part" open={c.plan.length === 0}>
              <summary>Script</summary>
              <p>{c.script}</p>
            </details>
          )}
          {c.plan.length > 0 && (
            <details className="build-part" open>
              <summary>Plan, {c.plan.length} sentences</summary>
              <ol>
                {c.plan.map((b) => (
                  <li key={b.at}>
                    <button type="button" disabled={!onSeek} onClick={() => onSeek?.(b.at)}>
                      <time>{clock(b.at)}</time>
                      <span>{b.say}</span>
                      <small>{b.see}</small>
                    </button>
                  </li>
                ))}
              </ol>
            </details>
          )}
          <ChainOfThought steps={c.steps} running={c.running} startedAt={c.startedAt} seconds={c.seconds} />
          {c.error && (
            <p className="build-error" role="alert">
              <Warning size={16} weight="fill" /> {c.error}
            </p>
          )}
        </div>
      </div>
      {c.question && <Question key={c.question} text={c.question} />}
      {c.running && (
        <footer className="build-foot">
          <small>You can edit when it is done.</small>
          <Button type="button" size="sm" variant="outline" onClick={() => void Api.StopAgent()}>
            <Stop size={13} weight="fill" /> Stop
          </Button>
        </footer>
      )}
    </section>
  );
}
