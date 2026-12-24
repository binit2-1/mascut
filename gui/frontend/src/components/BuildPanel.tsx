// A video while it is being made: what was asked, what is happening, the plan,
// and the questions only you can answer. It sits where the AI chat goes later.
import { Stop, Warning } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Api } from "../lib/api";
import type { Creation, Review } from "../lib/creation";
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

// Nothing is spent or downloaded until this is approved.
function Approval({ review: r }: { review: Review }) {
  const [script, setScript] = useState(r.script ?? "");
  const [change, setChange] = useState("");
  const [sent, setSent] = useState(false);
  const send = (text: string) => {
    setSent(true);
    void Api.ReviewCreate({ script: r.stage === "script" ? script : "", change: text });
  };
  const wish = change.trim();
  return (
    <form
      className="build-ask build-review"
      aria-label={r.stage === "script" ? "Approve the script" : "Approve the plan"}
      onSubmit={(e) => {
        e.preventDefault();
        if (wish) send(wish);
      }}
    >
      {r.stage === "script" ? (
        <>
          <strong>Is this script right?</strong>
          <Textarea
            value={script}
            disabled={sent}
            rows={9}
            aria-label="Script"
            onChange={(e) => setScript(e.target.value)}
          />
          <small>
            {script.trim().split(/\s+/).length} words. {r.cost && `Reading it aloud costs ${r.cost}.`}
          </small>
        </>
      ) : (
        <>
          <strong>Is this plan right?</strong>
          <small>{r.shots}. Nothing is downloaded yet.</small>
          {!!r.parts && (
            <small>
              This is the first of {r.parts} parts. The others are made the same way, and keep what you change
              here.
            </small>
          )}
          {r.moods && (
            <details className="build-moods">
              <summary>The character's moods</summary>
              <ul>
                {r.moods
                  .trim()
                  .split("\n")
                  .map((line) => {
                    const [, at, mood, words] = /^- (\S+) \*\*(.+?)\*\*: (.*)$/.exec(line) ?? [];
                    return (
                      <li key={at}>
                        <b>{mood}</b> {words}
                      </li>
                    );
                  })}
              </ul>
            </details>
          )}
        </>
      )}
      {r.note && <p role="alert">{r.note}</p>}
      <div className="build-change">
        <Input
          value={change}
          disabled={sent}
          placeholder={r.stage === "script" ? "Make the ending funnier" : "No memes in the middle part"}
          aria-label="What should change?"
          onChange={(e) => setChange(e.target.value)}
        />
        <Button type="submit" size="sm" variant="outline" disabled={sent || !wish}>
          Change it
        </Button>
      </div>
      <Button
        type="button"
        size="sm"
        disabled={sent || !!wish || (r.stage === "script" && !script.trim())}
        onClick={() => send("")}
      >
        {r.stage === "script" ? "Approve the script" : "Approve and make the video"}
      </Button>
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
    // To approve the plan you want to read it, from its start.
    const plan = c.review?.stage === "shots" ? view.current?.querySelector(".build-plan") : null;
    if (plan) plan.scrollIntoView({ block: "start" });
    else view.current?.scrollTo({ top: view.current.scrollHeight });
  }, [c.steps, c.question, c.plan, c.review]);
  return (
    <section className="chat build" aria-label="Making the video">
      <div className="chat-view" ref={view}>
        <div className="chat-user">{c.request}</div>
        <div className="chat-ai">
          {c.script && (
            <details className="build-part" open={c.plan.length === 0 && c.review?.stage !== "script"}>
              <summary>Script</summary>
              <p>{c.script}</p>
            </details>
          )}
          {c.plan.length > 0 && (
            <details className="build-part build-plan" open>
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
      {c.review && <Approval key={JSON.stringify(c.review)} review={c.review} />}
      {c.question && <Question key={c.question} text={c.question} />}
      {c.running && (
        <footer className="build-foot">
          <small>
            {c.extends ? "The video stays as it is until the part is done." : "You can edit when it is done."}
          </small>
          <Button type="button" size="sm" variant="outline" onClick={() => void Api.StopAgent()}>
            <Stop size={13} weight="fill" /> Stop
          </Button>
        </footer>
      )}
    </section>
  );
}
