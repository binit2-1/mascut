// The three steps that turn an empty project into a timed video: the script,
// the narration and the sync. Every step writes the same files the CLI and the
// agent use (script.txt, audio/, plan.json).

import {
  ArrowRight,
  CheckCircle,
  Circle,
  MicrophoneStage,
  SpeakerHigh,
  Waveform,
} from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { Api, errorText, type gui, type voice as VoiceModel } from "../lib/api";
import VoicePicker, { useVoice } from "./VoicePicker";

type Props = { dir: string; onChanged: () => void; onDone: () => void };

function Mark({ done }: { done: boolean }) {
  return done ? (
    <CheckCircle size={18} weight="fill" className="ok" />
  ) : (
    <Circle size={18} className="muted" />
  );
}

export default function SetupPanel({ dir, onChanged, onDone }: Props) {
  const [st, setSt] = useState<gui.Setup | null>(null);
  const [script, setScript] = useState("");
  const [voice, setVoice] = useVoice();
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [clean, setClean] = useState("natural");
  const [line, setLine] = useState("");
  const [report, setReport] = useState("");

  const refresh = async () => {
    const s = await Api.Setup(dir);
    setSt(s);
    return s;
  };

  // biome-ignore lint/correctness/useExhaustiveDependencies: load once per project
  useEffect(() => {
    refresh()
      .then((s) => setScript(s.script))
      .catch((e) => setError(errorText(e)));
  }, [dir]);

  const step = async (label: string, fn: () => Promise<unknown>) => {
    setError("");
    setReport("");
    setBusy(label);
    try {
      await fn();
      await refresh();
      onChanged();
    } catch (e) {
      const msg = errorText(e);
      if (!/no file chosen/.test(msg)) setError(msg);
    } finally {
      setBusy("");
    }
  };

  if (!st) return null;
  const savedScript = st.beats > 0 && script === st.script;

  return (
    <div className="setup">
      <header className="setup-heading">
        <h1>Script &amp; voice</h1>
        <Button type="button" size="sm" onClick={onDone} disabled={st.beats === 0 || busy !== ""}>
          Open timeline <ArrowRight size={16} />
        </Button>
      </header>
      <section>
        <h2>
          <Mark done={savedScript} /> 1. Script
        </h2>
        <p className="muted">
          What the narrator says. Each sentence becomes a beat (one visual). Your agent can write this too.
        </p>
        <Textarea
          aria-label="Narration script"
          value={script}
          onChange={(e) => setScript(e.target.value)}
          rows={8}
          placeholder="Rust promises memory safety without a garbage collector. But how does it actually do that?"
        />
        <div className="row">
          <Button
            type="button"
            size="sm"
            disabled={!script.trim() || busy !== "" || savedScript}
            onClick={() => step("script", () => Api.SaveScript(dir, script))}
          >
            {busy === "script" ? "Saving…" : st.beats > 0 ? "Update beats" : "Save script"}
          </Button>
          {st.beats > 0 && (
            <span className="muted">
              {st.beats} beats{st.transcribed ? ", timed to the narration" : ", timing estimated"}
            </span>
          )}
        </div>
      </section>

      <section>
        <h2>
          <Mark done={st.narration} /> 2. Voice-over
        </h2>
        <p className="muted">Import your recording, or choose a voice that reads the script.</p>
        <div className="row">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={busy !== ""}
            onClick={() =>
              step("import", async () => {
                setReport(await Api.ImportNarration(dir, clean, line));
                setLine("");
              })
            }
          >
            <MicrophoneStage size={16} /> {busy === "import" ? "Importing…" : "Import recording…"}
          </Button>
          <NativeSelect
            aria-label="Clean the recording"
            size="sm"
            value={clean}
            disabled={busy !== ""}
            onChange={(e) => setClean(e.target.value)}
          >
            <NativeSelectOption value="natural">Clean: natural</NativeSelectOption>
            <NativeSelectOption value="strong">Clean: strong (echo, noisy room)</NativeSelectOption>
            <NativeSelectOption value="off">Only even out the volume</NativeSelectOption>
          </NativeSelect>
          {st.transcribed && st.lines.length > 0 && (
            <NativeSelect
              aria-label="What you recorded"
              size="sm"
              value={line}
              disabled={busy !== ""}
              onChange={(e) => setLine(e.target.value)}
            >
              <NativeSelectOption value="">I recorded the whole script</NativeSelectOption>
              {st.lines.map((l) => (
                <NativeSelectOption key={l.id} value={l.id}>
                  Only: {l.text.length > 60 ? `${l.text.slice(0, 57)}…` : l.text}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
        </div>
        {st.transcribed && (
          <p className="muted">
            In a finished video, pictures and faces move along with your words. You don't need to sync again.
          </p>
        )}
        {report && <pre className="notice">{report}</pre>}
        <div className="row setup-or">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={busy !== "" || st.beats === 0}
            onClick={() => step("voice", () => Api.GenerateVoice(dir, voice as VoiceModel.Choice))}
          >
            <SpeakerHigh size={16} /> {busy === "voice" ? "Reading…" : "Read the script aloud"}
          </Button>
        </div>
        <VoicePicker
          value={voice}
          onChange={setVoice}
          letters={st.script.length}
          robot
          disabled={busy !== ""}
        />
      </section>

      <section>
        <h2>
          <Mark done={st.transcribed} /> 3. Sync
        </h2>
        <p className="muted">
          Listens to the narration on this computer and lines every beat and caption up with the spoken words.
          The first run downloads the speech model, so it takes a minute.
        </p>
        <Button
          type="button"
          size="sm"
          disabled={busy !== "" || !st.narration || st.beats === 0}
          onClick={() => step("sync", () => Api.SyncToNarration(dir))}
        >
          <Waveform size={16} /> {busy === "sync" ? "Syncing…" : "Sync to narration"}
        </Button>
      </section>
      {error && <pre className="notice error">{error}</pre>}
    </div>
  );
}
