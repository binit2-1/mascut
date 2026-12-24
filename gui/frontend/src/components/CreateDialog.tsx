// Say what the video is about, or choose a recording. The project opens in the
// editor straight away, and the first draft is made there.
import { FileAudio, X } from "@phosphor-icons/react";
import { useCallback, useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, type gui, type plan, type voice as VoiceModel } from "../lib/api";
import { showCharacters, useCharacters } from "../lib/characters";
import { startCreation } from "../lib/creation";
import { fileName, isAudio, isRecording, useFileDrop } from "../lib/drop";
import type { Background } from "../renderer/types";
import { AgentSelect, useAgents } from "./Agents";
import BackgroundPicker from "./BackgroundPicker";
import Figure from "./Figure";
import { type Mine, OwnMediaPicker, takeIn } from "./OwnMedia";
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
  recording,
  pictures,
  formats,
  onClose,
  onCreated,
}: {
  open: boolean;
  idea: string;
  /** A recording that was dropped on the window. */
  recording: string;
  /** Pictures and clips that were dropped on the window. */
  pictures: string[];
  formats: plan.FormatSpec[];
  onClose: () => void;
  onCreated: (p: gui.ProjectInfo) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [file, setFile] = useState("");
  const [idea, setIdea] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [voice, setVoice] = useVoice();
  const [format, setFormat] = useState("landscape");
  const [background, setBackground] = useState<Background | null>(null);
  const [backgroundFile, setBackgroundFile] = useState("");
  const characters = useCharacters();
  const [character, setCharacter] = useState("");
  const [ownOnly, setOwnOnly] = useState(false);
  const [mine, setMine] = useState<Mine[]>([]);
  const mineRef = useRef(mine);
  mineRef.current = mine;
  const addMine = useCallback((paths: string[]) => {
    takeIn(mineRef.current, paths)
      .then(({ list, left }) => {
        setMine(list);
        setError(left ? `Left out: ${left}` : "");
      })
      .catch((e) => setError(errorText(e)));
  }, []);
  const [sounds, setSounds] = useState(false);
  const [music, setMusic] = useState("");
  const [approve, setApprove] = useState(() => localStorage.getItem("approve") !== "no");
  const { engine, setEngine, accounts, account, name: engineName } = useAgents(open);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      if (asked) {
        setIdea(asked);
        setSeconds(0);
        setFile("");
      }
      if (recording) setFile(recording);
      if (pictures.length) addMine(pictures);
      d.showModal();
    }
    if (!open && d.open) d.close();
  }, [open, asked, recording, pictures, addMine]);
  useFileDrop(open && !running, (paths) => {
    const voice = paths.find(isAudio);
    if (voice) setFile(voice);
    const rest = paths.filter((p) => !isAudio(p));
    if (rest.length) addMine(rest);
    else setError("");
  });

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
    setRunning(true);
    const text = idea.trim();
    try {
      await startCreation(
        file ? `Make a video from ${fileName(file)}` : text,
        () =>
          Api.CreateVideo({
            audio: file,
            idea: file ? "" : text,
            seconds,
            voice: voice as VoiceModel.Choice,
            language: voice.language,
            format,
            engine,
            background: background ?? {},
            backgroundFile,
            character: characters.some((c) => c.id === character) ? character : "",
            ownOnly,
            mine: mine.map(({ path, use, must, hidden }) => ({ path, use, must, hidden })),
            sounds,
            music: ownOnly ? "" : music,
            approve,
          } as unknown as gui.NewVideo),
        onCreated,
      );
      setFile("");
      setIdea("");
      setMine([]);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setRunning(false);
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
                <NativeSelectOption value="300">5 minutes</NativeSelectOption>
                <NativeSelectOption value="600">10 minutes</NativeSelectOption>
                <NativeSelectOption value="1200">20 minutes</NativeSelectOption>
                <NativeSelectOption value="1800">30 minutes</NativeSelectOption>
              </NativeSelect>
              <span className="create-label">Read by</span>
              <VoicePicker value={voice} onChange={setVoice} />
            </div>
          )}
          <button type="button" className="create-file" data-chosen={!!file || undefined} onClick={pick}>
            <FileAudio size={22} weight="light" />
            <strong>{file ? fileName(file) : "Or use your own recording"}</strong>
            <small>{file ? "Click to choose another" : "Choose it, or drop it here"}</small>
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
          <OwnMediaPicker
            list={mine}
            onAdd={addMine}
            onList={setMine}
            format={format}
            engineName={engineName}
          />
          <div className="create-ai">
            <span>{mine.length ? "Other pictures" : "Pictures"}</span>
            <NativeSelect
              size="sm"
              value={ownOnly ? "own" : "web"}
              aria-label="Pictures"
              onChange={(e) => setOwnOnly(e.target.value === "own")}
            >
              <NativeSelectOption value="web">Memes, photos and clips from the internet</NativeSelectOption>
              <NativeSelectOption value="own">Nothing from the internet</NativeSelectOption>
            </NativeSelect>
            {ownOnly && (
              <small>
                {mine.length
                  ? "Only your files, text, code, diagrams and your character."
                  : "Only text, code, diagrams, numbers and your character."}
              </small>
            )}
          </div>
          <div className="create-ai">
            <span>Sound</span>
            <NativeSelect
              size="sm"
              value={sounds ? "few" : "none"}
              aria-label="Sound effects"
              onChange={(e) => setSounds(e.target.value === "few")}
            >
              <NativeSelectOption value="none">No sound effects</NativeSelectOption>
              <NativeSelectOption value="few">A few sound effects</NativeSelectOption>
            </NativeSelect>
            {!ownOnly && (
              <NativeSelect
                size="sm"
                value={music}
                aria-label="Music"
                onChange={(e) => setMusic(e.target.value)}
              >
                <NativeSelectOption value="">No music</NativeSelectOption>
                {["fun", "upbeat", "groovy", "chill", "warm", "adventure", "tense", "sad"].map((m) => (
                  <NativeSelectOption key={m} value={m}>
                    Quiet {m} music
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            )}
          </div>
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
          <fieldset className="create-part">
            <legend>Background</legend>
            <BackgroundPicker
              value={background}
              file={backgroundFile.split("/").at(-1)}
              onSet={(b) => {
                setBackground(b);
                if (b?.color) setBackgroundFile("");
              }}
              onPickFile={async () => {
                const chosen = await Api.PickBackground().catch(() => "");
                if (!chosen) return;
                setBackgroundFile(chosen);
                setBackground({ dim: 0.3 });
              }}
            />
          </fieldset>
          <fieldset className="create-part">
            <legend>Told by</legend>
            <div className="char-pick">
              <button type="button" aria-pressed={!character} onClick={() => setCharacter("")}>
                Only the voice
              </button>
              {open &&
                characters.map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    aria-pressed={character === c.id}
                    onClick={() => setCharacter(c.id)}
                  >
                    <Figure of={c} />
                    {c.name}
                  </button>
                ))}
              <button type="button" onClick={() => showCharacters()}>
                {characters.length ? "Edit characters" : "Add a character"}
              </button>
            </div>
          </fieldset>
          <div className="create-ai">
            <span>Made with</span>
            <AgentSelect engine={engine} accounts={accounts} onEngine={setEngine} />
            <small>
              {account && !account.signedIn
                ? "Not signed in yet. Sign in from the AI tab of any project."
                : ownOnly
                  ? "Your words go to it."
                  : "Your words go to it. Pictures are searched for online."}
              {account?.note && ` ${account.note}`}
            </small>
          </div>
        </>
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
        {!file && seconds > 100 && (
          <p className="notice" role="status">
            A video this long is made in parts of about a minute, each in 5 to 10 minutes: about{" "}
            {Math.round((seconds / 60) * 7.5)} minutes in all. Every part is saved, so it can carry on if your
            AI reaches its limit.
          </p>
        )}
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
          disabled={running || (!file && !idea.trim()) || (account && !account.signedIn)}
          onClick={() => void create()}
        >
          {running ? "Opening the editor…" : "Create video"}
        </Button>
      </footer>
    </dialog>
  );
}
