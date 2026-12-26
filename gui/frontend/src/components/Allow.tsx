// What the AI may do on this computer: one picture at a time, or everything.
import { Camera, ShieldWarning, TerminalWindow } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Api } from "../lib/api";

/** What the AI wants to do; internal/gui/shoot.go. */
export type Wish = {
  what: "app" | "screen" | "computer";
  /** computer: what for, in the AI's own words */
  why?: string;
  name?: string;
  steps?: string;
  film?: boolean;
  wait?: number;
};

/** Asks before an app is opened, the screen is captured, or files and commands are used. */
export function AllowCard({ wish: w, who }: { wish: Wish; who: string }) {
  const [sent, setSent] = useState(false);
  const answer = (yes: boolean) => {
    setSent(true);
    void Api.AnswerAllow(yes);
  };
  const thing = w.what === "app" ? w.name : "your screen";
  return (
    <section className="build-ask allow" role="alert" aria-label="Permission">
      <strong>
        {w.what === "computer" ? <TerminalWindow size={16} /> : <Camera size={16} />}{" "}
        {w.what === "computer"
          ? `Let ${who} use your computer for this request?`
          : w.film
            ? `Film ${thing}?`
            : `Take a picture of ${thing}?`}
      </strong>
      {w.what === "computer" ? (
        <>
          <p>
            {who} says: “{w.why}”
          </p>
          <p>
            Until this answer is finished, it can then read your files, run commands and use its skills, not
            only what it says here. The next request asks again.
          </p>
        </>
      ) : w.what === "app" ? (
        <p>
          Mascut opens it on a hidden screen, without your files and accounts. {who} sees the{" "}
          {w.film ? "clip" : "picture"}.
        </p>
      ) : (
        <p>
          {who} sees what is on it, so close anything private first.{" "}
          {w.wait
            ? `After you allow it, you have ${w.wait} seconds to bring up what should be seen.`
            : "Your system then asks what to capture."}
        </p>
      )}
      {w.steps && (
        <p>
          What it does there: <code>{w.steps}</code>
        </p>
      )}
      <div>
        <Button type="button" size="sm" disabled={sent} onClick={() => answer(true)}>
          Allow
        </Button>
        <Button type="button" size="sm" variant="ghost" disabled={sent} onClick={() => answer(false)}>
          Don't allow
        </Button>
      </div>
    </section>
  );
}

/** Full access is kept for each agent, and is off until somebody turns it on. */
export function useFullAccess(engine: string) {
  const key = `full-access:${engine}`;
  const [changed, setChanged] = useState<Record<string, boolean>>({});
  const full = changed[key] ?? localStorage.getItem(key) === "yes";
  const setFull = (on: boolean) => {
    if (on) localStorage.setItem(key, "yes");
    else localStorage.removeItem(key);
    setChanged((all) => ({ ...all, [key]: on }));
  };
  return [full, setFull] as const;
}

export function FullAccessDialog({
  who,
  note,
  onGive,
  onClose,
}: {
  who: string;
  note?: string;
  onGive: () => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => dialog.current?.showModal(), []);
  return (
    <dialog ref={dialog} className="np-dialog full-access" aria-labelledby="full-title" onClose={onClose}>
      <h2 id="full-title">
        <ShieldWarning size={20} weight="fill" /> Give {who} full access?
      </h2>
      <p>In this chat, {who} can then use your computer like it does in a terminal:</p>
      <ul>
        <li>read all your files</li>
        <li>run commands, and change or delete files</li>
        <li>use the skills you installed for it</li>
      </ul>
      <p>
        You are not asked before each step. A website or file it reads could try to trick it, so turn this on
        only when you need it. With it off, {who} asks you when a request needs your files or commands, and
        gets them for that request only.
      </p>
      <p>The video itself still changes only when you press Apply.</p>
      {note && <p>{note}</p>}
      <footer>
        <Button type="button" variant="outline" onClick={() => dialog.current?.close()}>
          Keep it off
        </Button>
        <Button
          type="button"
          onClick={() => {
            onGive();
            dialog.current?.close();
          }}
        >
          Give full access
        </Button>
      </footer>
    </dialog>
  );
}
