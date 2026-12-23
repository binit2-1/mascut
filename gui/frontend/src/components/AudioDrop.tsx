// Asks what a dropped audio file is, and puts it there: the voice, the music
// or a sound effect.
import { MicrophoneStage, MusicNote, SpeakerHigh, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, type gui } from "../lib/api";
import { fileName } from "../lib/drop";
import type { PPlan } from "../lib/editor";

const uses = [
  { id: "voice", name: "Your voice", hint: "It replaces the narration", icon: MicrophoneStage },
  { id: "music", name: "Music", hint: "Quietly under the voice", icon: MusicNote },
  { id: "sound", name: "Sound effect", hint: "Once, at the playhead", icon: SpeakerHigh },
] as const;

export const soundUses = [
  ["joke", "Joke"],
  ["fail", "Fail"],
  ["surprise", "Surprise"],
  ["reveal", "Reveal"],
  ["good", "Success"],
  ["point", "Point"],
  ["typing", "Typing"],
];

export default function AudioDrop({
  dir,
  file,
  as: asked,
  plan,
  time,
  onUsed,
  onClose,
}: {
  dir: string;
  file: string;
  /** What it is, when that is already clear. */
  as?: string;
  plan: PPlan;
  time: number;
  onUsed: (edit: gui.EditResult, note: string) => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [as, setAs] = useState(asked ?? "");
  const [seconds, setSeconds] = useState(0);
  const [clean, setClean] = useState("natural");
  const [line, setLine] = useState("");
  const [keep, setKeep] = useState(false);
  const [use, setUse] = useState("joke");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  useEffect(() => {
    let gone = false;
    Api.GuessAudio(file)
      .then((g) => {
        if (gone) return;
        setSeconds(g.seconds);
        setAs((now) => now || g.as);
      })
      .catch((e) => !gone && setError(errorText(e)));
    return () => {
      gone = true;
    };
  }, [file]);

  const add = async () => {
    setBusy(true);
    setError("");
    try {
      const r = await Api.UseAudio(dir, file, as, time, clean, line);
      let note = r.note;
      if (as === "sound" && keep) {
        const name = fileName(file).replace(/\.[^.]+$/, "");
        await Api.KeepSound(file, name, use)
          .then(() => {
            note += " It is in your library too.";
          })
          .catch((e) => {
            note += ` It could not be kept in your library: ${errorText(e)}`;
          });
      }
      onUsed(r.edit, note);
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <dialog
      ref={dialog}
      className="np-dialog audio-drop"
      aria-labelledby="audio-drop-title"
      onClose={onClose}
      onCancel={(e) => busy && e.preventDefault()}
    >
      <header className="np-head">
        <h2 id="audio-drop-title">Your voice, music or a sound effect?</h2>
        {!busy && (
          <Button type="button" variant="ghost" size="icon-xs" aria-label="Close" onClick={onClose}>
            <X />
          </Button>
        )}
      </header>
      <div className="audio-drop-body">
        <p className="muted">
          {fileName(file)}
          {seconds > 0 && `, ${seconds < 10 ? seconds.toFixed(1) : Math.round(seconds)} seconds`}
        </p>
        <div className="audio-uses">
          {uses.map(({ id, name, hint, icon: Icon }) => (
            <button key={id} type="button" disabled={busy} aria-pressed={as === id} onClick={() => setAs(id)}>
              <Icon size={22} weight="light" />
              <strong>{name}</strong>
              <small>{hint}</small>
            </button>
          ))}
        </div>
        {as === "voice" && (
          <div className="audio-drop-more">
            <NativeSelect
              size="sm"
              aria-label="What you recorded"
              value={line}
              disabled={busy}
              onChange={(e) => setLine(e.target.value)}
            >
              <NativeSelectOption value="">The whole script</NativeSelectOption>
              {plan.beats
                .filter((b) => b.text)
                .map((b) => (
                  <NativeSelectOption key={b.id} value={b.id}>
                    Only: {b.text.length > 50 ? `${b.text.slice(0, 47)}…` : b.text}
                  </NativeSelectOption>
                ))}
            </NativeSelect>
            <NativeSelect
              size="sm"
              aria-label="Clean the recording"
              value={clean}
              disabled={busy}
              onChange={(e) => setClean(e.target.value)}
            >
              <NativeSelectOption value="natural">Clean: natural</NativeSelectOption>
              <NativeSelectOption value="strong">Clean: strong (echo, noisy room)</NativeSelectOption>
              <NativeSelectOption value="off">Only even out the volume</NativeSelectOption>
            </NativeSelect>
            <small>Pictures, captions and faces move along with your words.</small>
          </div>
        )}
        {as === "sound" && (
          <div className="audio-drop-more">
            <Label>
              <Checkbox checked={keep} disabled={busy} onCheckedChange={(on) => setKeep(on === true)} />
              Also keep it in my library, for other videos
            </Label>
            {keep && (
              <NativeSelect
                size="sm"
                aria-label="What it is good for"
                value={use}
                onChange={(e) => setUse(e.target.value)}
              >
                {soundUses.map(([id, name]) => (
                  <NativeSelectOption key={id} value={id}>
                    {name}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            )}
          </div>
        )}
        {error && (
          <p role="alert" className="notice error">
            {error}
          </p>
        )}
      </div>
      <footer className="np-foot">
        <Button type="button" className="pill" disabled={busy || !as} onClick={() => void add()}>
          {busy ? (as === "voice" ? "Listening to it…" : "Adding…") : "Add to the video"}
        </Button>
      </footer>
    </dialog>
  );
}
