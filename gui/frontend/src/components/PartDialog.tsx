// Makes the open video longer: say what comes next, and it is written, read
// and given its pictures inside the same project.
import { FileAudio, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, gui, type voice as VoiceModel } from "../lib/api";
import { startPart } from "../lib/creation";
import { fileName } from "../lib/drop";
import type { PPlan } from "../lib/editor";
import { AgentSelect, useAgents } from "./Agents";
import VoicePicker, { useVoice } from "./VoicePicker";

export const partLengths = [15, 30, 60, 120, 300, 600];
export const lengthName = (s: number) =>
  s < 60 ? `${s} seconds` : s === 60 ? "1 minute" : `${Math.round(s / 6) / 10} minutes`;

export default function PartDialog({
  dir,
  plan: p,
  after: near,
  onClose,
}: {
  dir: string;
  plan: PPlan;
  /** The sentence at the playhead or in the selection. */
  after: string;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [request, setRequest] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [after, setAfter] = useState("");
  const [audio, setAudio] = useState("");
  const [voice, setVoice] = useVoice();
  const [sounds, setSounds] = useState(false);
  const [approve, setApprove] = useState(() => localStorage.getItem("approve") !== "no");
  const { engine, setEngine, accounts, account } = useAgents(true);
  const [cost, setCost] = useState("");
  const [error, setError] = useState("");
  const [running, setRunning] = useState(false);
  const person = !p.audio?.voice; // a recording of somebody, which no machine can go on with
  useEffect(() => {
    dialog.current?.showModal();
    dialog.current?.querySelector("textarea")?.focus();
  }, []);

  const part = () =>
    gui.NewPart.createFrom({
      request: request.trim(),
      after,
      seconds,
      audio,
      engine,
      voice: person && !audio ? (voice as VoiceModel.Choice) : {},
      sounds,
      approve,
    });
  // biome-ignore lint/correctness/useExhaustiveDependencies: only these change the price
  useEffect(() => {
    const wait = setTimeout(() => {
      Api.PartCost(dir, part())
        .then(setCost)
        .catch(() => setCost(""));
    }, 300);
    return () => clearTimeout(wait);
  }, [dir, request, seconds, audio, voice, person]);

  const add = async () => {
    setError("");
    setRunning(true);
    try {
      await startPart(dir, part());
      onClose();
    } catch (e) {
      setError(errorText(e));
      setRunning(false);
    }
  };
  const said = p.beats.find((b) => b.id === near)?.text ?? "";
  return (
    <dialog
      ref={dialog}
      className="np-dialog create"
      aria-labelledby="part-title"
      onClose={onClose}
      onCancel={(e) => running && e.preventDefault()}
    >
      <header className="np-head">
        <h2 id="part-title">Add a part</h2>
        {!running && (
          <Button type="button" variant="ghost" size="icon-xs" aria-label="Close" onClick={onClose}>
            <X />
          </Button>
        )}
      </header>
      <div className="create-body">
        <div className="create-idea">
          <textarea
            rows={3}
            value={request}
            aria-label="What does the new part tell?"
            placeholder={
              audio
                ? "Anything to keep in mind for the pictures? You can leave this empty."
                : "What comes next? For example: show what happens when two of them write at once"
            }
            onChange={(e) => setRequest(e.target.value)}
          />
          {!audio && (
            <NativeSelect
              size="sm"
              value={String(seconds)}
              aria-label="Length of the new part"
              onChange={(e) => setSeconds(Number(e.target.value))}
            >
              <NativeSelectOption value="0">Length from the text</NativeSelectOption>
              {partLengths.map((s) => (
                <NativeSelectOption key={s} value={String(s)}>
                  {lengthName(s)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
          <NativeSelect
            size="sm"
            value={after}
            aria-label="Place in the video"
            onChange={(e) => setAfter(e.target.value)}
          >
            <NativeSelectOption value="">At the end</NativeSelectOption>
            {said && near !== p.beats.at(-1)?.id && (
              <NativeSelectOption value={near}>
                After “{said.length > 42 ? `${said.slice(0, 40)}…` : said}”
              </NativeSelectOption>
            )}
            <NativeSelectOption value="start">At the very beginning</NativeSelectOption>
          </NativeSelect>
          {person && !audio && (
            <>
              <span className="create-label">Read by</span>
              <VoicePicker value={voice} onChange={setVoice} />
            </>
          )}
        </div>
        <button
          type="button"
          className="create-file"
          data-chosen={!!audio || undefined}
          onClick={() =>
            void Api.PickAudio()
              .then((f) => f && setAudio(f))
              .catch((e) => setError(errorText(e)))
          }
        >
          <FileAudio size={22} weight="light" />
          <strong>{audio ? fileName(audio) : "Or use your own recording of the part"}</strong>
          <small>{audio ? "Click to choose another" : person ? "You speak in this video" : ""}</small>
        </button>
        {audio && (
          <Button type="button" variant="ghost" size="sm" onClick={() => setAudio("")}>
            Use a text instead
          </Button>
        )}
        <Label className="create-approve">
          <Checkbox checked={sounds} onCheckedChange={(on) => setSounds(on === true)} />A few sound effects
        </Label>
        <div className="create-ai">
          <span>Made with</span>
          <AgentSelect engine={engine} accounts={accounts} onEngine={setEngine} />
          <small>
            {account && !account.signedIn
              ? "Not signed in yet."
              : `The rest of the video stays as it is.${cost ? ` Reading the part aloud costs ${cost}.` : ""}`}
          </small>
        </div>
        <Label className="create-approve">
          <Checkbox
            checked={approve}
            onCheckedChange={(on) => {
              setApprove(on === true);
              localStorage.setItem("approve", on ? "yes" : "no");
            }}
          />
          Let me approve the script and the plan first
        </Label>
        {error && (
          <p role="alert" className="notice error">
            {error}
          </p>
        )}
      </div>
      <footer className="np-foot">
        <Button
          type="button"
          className="pill"
          disabled={running || (!audio && !request.trim()) || (account && !account.signedIn)}
          onClick={() => void add()}
        >
          {running ? "Starting…" : "Add it to the video"}
        </Button>
      </footer>
    </dialog>
  );
}
