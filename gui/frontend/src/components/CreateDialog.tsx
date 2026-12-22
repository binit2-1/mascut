// Say what the video is about, or choose a recording, then watch the first
// draft being made.
import { FileAudio, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, type agent, errorText, type gui, type plan, type voice as VoiceModel } from "../lib/api";
import { addStep, ChainOfThought, type Step } from "./ChainOfThought";
import VoicePicker, { LanguageSelect, useVoice } from "./VoicePicker";

const shapes: Record<string, string> = {
  landscape: "YouTube",
  vertical: "Shorts, Reels",
  portrait: "Feed",
  square: "Square",
};

export default function CreateDialog({
  open,
  idea: asked,
  formats,
  onClose,
  onCreated,
}: {
  open: boolean;
  idea: string;
  formats: plan.FormatSpec[];
  onClose: () => void;
  onCreated: (p: gui.ProjectInfo) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const log = useRef<HTMLDivElement>(null);
  const [file, setFile] = useState("");
  const [idea, setIdea] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [voice, setVoice] = useVoice();
  const [format, setFormat] = useState("landscape");
  const [engine, setEngine] = useState(() => localStorage.getItem("agent-engine") ?? "claude");
  const [accounts, setAccounts] = useState<agent.Account[]>([]);
  const [steps, setSteps] = useState<Step[]>([]);
  const [startedAt, setStartedAt] = useState(0);
  const [error, setError] = useState("");
  const running = startedAt > 0;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      if (asked) {
        setIdea(asked);
        setSeconds(0);
        setFile("");
      }
      d.showModal();
      Api.AgentAccounts()
        .then((a) => setAccounts(a ?? []))
        .catch(() => {});
    }
    if (!open && d.open) d.close();
  }, [open, asked]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: follow the newest step
  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [steps]);

  const account = accounts.find((a) => a.engine === engine);
  const pick = async () => {
    try {
      const chosen = await Api.PickAudio();
      if (chosen) setFile(chosen);
      setError("");
    } catch (e) {
      setError(errorText(e));
    }
  };
  const create = async () => {
    setError("");
    setSteps([]);
    setStartedAt(Date.now());
    const off = EventsOn("create:event", (e: Step) => setSteps((s) => addStep(s, e)));
    try {
      onCreated(
        file
          ? await Api.CreateFromAudio(file, voice.language, format, engine)
          : await Api.CreateFromIdea(idea.trim(), seconds, voice as VoiceModel.Choice, format, engine),
      );
      setFile("");
      setIdea("");
    } catch (e) {
      const message = errorText(e);
      setError(/context canceled|killed/.test(message) ? "Stopped." : message);
    } finally {
      off();
      setStartedAt(0);
    }
  };

  return (
    <dialog
      ref={dialog}
      className="np-dialog create"
      aria-labelledby="create-title"
      onClose={onClose}
      onCancel={(e) => running && e.preventDefault()}
    >
      <header className="np-head">
        <h2 id="create-title">Create a video</h2>
        {!running && (
          <Button type="button" variant="ghost" size="icon-xs" aria-label="Close" onClick={onClose}>
            <X />
          </Button>
        )}
      </header>
      <div className="create-body">
        {running ? (
          <div className="create-log" ref={log}>
            <p>Every minute of video takes a good while to make. The project opens when it is ready.</p>
            <ChainOfThought steps={steps} running startedAt={startedAt} />
          </div>
        ) : (
          <>
            {!file && (
              <div className="create-idea">
                <textarea
                  rows={3}
                  value={idea}
                  aria-label="What is the video about?"
                  placeholder="What is the video about? For example: why Google made Go, in 30 seconds"
                  onChange={(e) => setIdea(e.target.value)}
                />
                <NativeSelect
                  size="sm"
                  value={String(seconds)}
                  aria-label="Length"
                  onChange={(e) => setSeconds(Number(e.target.value))}
                >
                  <NativeSelectOption value="0">Length from the text</NativeSelectOption>
                  <NativeSelectOption value="15">15 seconds</NativeSelectOption>
                  <NativeSelectOption value="30">30 seconds</NativeSelectOption>
                  <NativeSelectOption value="60">1 minute</NativeSelectOption>
                  <NativeSelectOption value="120">2 minutes</NativeSelectOption>
                </NativeSelect>
                <span className="create-label">Read by</span>
                <VoicePicker value={voice} onChange={setVoice} />
              </div>
            )}
            <button type="button" className="create-file" data-chosen={!!file || undefined} onClick={pick}>
              <FileAudio size={22} weight="light" />
              <strong>{file ? file.split("/").at(-1) : "Or use your own recording"}</strong>
              <small>{file ? "Click to choose another" : "Any audio or video file with the voice"}</small>
            </button>
            {file && (
              <div className="create-ai">
                <span>The recording is in</span>
                <LanguageSelect
                  value={voice.language}
                  onChange={(language) => setVoice({ engine: voice.engine, voice: "", language })}
                />
                <Button type="button" variant="ghost" size="sm" onClick={() => setFile("")}>
                  Use a text instead
                </Button>
              </div>
            )}
            <fieldset className="create-shapes">
              <legend>Shape</legend>
              {["landscape", "vertical", "portrait", "square"]
                .map((id) => formats.find((f) => f.id === id))
                .filter((f) => !!f)
                .map((f) => (
                  <button
                    key={f.id}
                    type="button"
                    aria-pressed={format === f.id}
                    onClick={() => setFormat(f.id)}
                  >
                    <i style={{ aspectRatio: `${f.width} / ${f.height}` }} />
                    {shapes[f.id]}
                  </button>
                ))}
            </fieldset>
            <div className="create-ai">
              <span>Made with</span>
              <NativeSelect
                size="sm"
                value={engine}
                aria-label="Which AI to use"
                onChange={(e) => {
                  setEngine(e.target.value);
                  localStorage.setItem("agent-engine", e.target.value);
                }}
              >
                <NativeSelectOption value="claude">Claude</NativeSelectOption>
                <NativeSelectOption value="codex">Codex</NativeSelectOption>
              </NativeSelect>
              <small>
                {account && !account.signedIn
                  ? "Not signed in yet. Sign in from the AI tab of any project."
                  : "Your words go to it. Pictures are searched for online."}
              </small>
            </div>
          </>
        )}
        {error && (
          <p role="alert" className="notice error">
            {error}
          </p>
        )}
      </div>
      <footer className="np-foot">
        {running ? (
          <Button type="button" variant="outline" className="pill" onClick={() => void Api.StopAgent()}>
            Stop
          </Button>
        ) : (
          <Button
            type="button"
            className="pill"
            disabled={(!file && !idea.trim()) || (account && !account.signedIn)}
            onClick={() => void create()}
          >
            Create video
          </Button>
        )}
      </footer>
    </dialog>
  );
}
