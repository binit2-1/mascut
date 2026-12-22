// Characters: upload one drawing, and the AI makes a mood for every feeling.
// Here they are looked at, corrected and removed.
import { ImageSquare, Plus, Trash, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, errorText } from "../lib/api";
import {
  loadCharacters,
  showCharacters,
  useCharacters,
  useCharactersOpen,
  useMoods,
} from "../lib/characters";
import Figure from "./Figure";

export default function Characters() {
  const open = useCharactersOpen();
  const dialog = useRef<HTMLDialogElement>(null);
  const all = useCharacters();
  const moods = useMoods();
  const [id, setId] = useState("");
  const [adding, setAdding] = useState(false);
  const [mood, setMood] = useState("");
  const [file, setFile] = useState("");
  const [name, setName] = useState("");
  const [redraw, setRedraw] = useState(false);
  const [engine, setEngine] = useState(() => localStorage.getItem("agent-engine") ?? "claude");
  const [remark, setRemark] = useState("");
  const [busy, setBusy] = useState("");
  const [steps, setSteps] = useState<string[]>([]);
  const [removing, setRemoving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      d.showModal();
      loadCharacters().catch((e) => setError(errorText(e)));
    }
    if (!open && d.open) d.close();
  }, [open]);
  useEffect(
    () =>
      EventsOn("character:event", (e: { kind: string; text: string }) => {
        if (e.kind === "step") setSteps((s) => (s.includes(e.text) ? s : [...s, e.text]));
      }),
    [],
  );

  const one = all.find((c) => c.id === id) ?? all[0];
  const add = adding || !one;
  const vector = file.toLowerCase().endsWith(".svg");

  const run = async (what: string, work: () => Promise<{ id: string } | undefined>) => {
    setBusy(what);
    setSteps([]);
    setError("");
    setRemoving(false);
    try {
      const made = await work();
      await loadCharacters();
      if (made) {
        setId(made.id);
        setAdding(false);
        setFile("");
        setName("");
      }
      setRemark("");
    } catch (e) {
      const text = errorText(e);
      if (!/context canceled/.test(text)) setError(text);
    } finally {
      setBusy("");
    }
  };
  const pick = async () => {
    const chosen = await Api.PickDrawing().catch(() => "");
    if (!chosen) return;
    setFile(chosen);
    setRedraw(false);
    setName((n) => n || (chosen.split("/").at(-1) ?? "").replace(/\.\w+$/, ""));
  };

  const progress = busy && (
    <div className="chars-busy" role="status">
      <ol>
        {steps.map((s) => (
          <li key={s}>{s}</li>
        ))}
      </ol>
      <span>{busy}</span>
      <Button type="button" size="sm" variant="outline" onClick={() => void Api.StopAgent()}>
        Stop
      </Button>
    </div>
  );
  const engines = (
    <NativeSelect
      size="sm"
      value={engine}
      disabled={!!busy}
      aria-label="Which AI draws the moods"
      onChange={(e) => {
        setEngine(e.target.value);
        localStorage.setItem("agent-engine", e.target.value);
      }}
    >
      <NativeSelectOption value="claude">Claude</NativeSelectOption>
      <NativeSelectOption value="codex">Codex</NativeSelectOption>
    </NativeSelect>
  );

  return (
    <dialog
      ref={dialog}
      className="np-dialog chars"
      aria-labelledby="chars-title"
      onClose={() => showCharacters(false)}
    >
      <header className="np-head">
        <h2 id="chars-title">Characters</h2>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          aria-label="Close"
          onClick={() => showCharacters(false)}
        >
          <X />
        </Button>
      </header>
      {open && (
        <div className="chars-body">
          {all.length > 0 && (
            <nav className="chars-list" aria-label="Your characters">
              {all.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  aria-pressed={!add && c === one}
                  onClick={() => {
                    setId(c.id);
                    setAdding(false);
                    setMood("");
                    setRemoving(false);
                    setError("");
                  }}
                >
                  <Figure of={c} />
                  {c.name}
                </button>
              ))}
              <button type="button" aria-pressed={add} onClick={() => setAdding(true)}>
                <Plus size={20} /> New
              </button>
            </nav>
          )}
          {add ? (
            <section className="chars-new">
              <p>
                Give Mascut one drawing of your character. The AI makes it explain, point, laugh, cry and
                more, and its mouth follows the voice of your video.
              </p>
              <button
                type="button"
                className="create-file"
                data-chosen={!!file || undefined}
                disabled={!!busy}
                onClick={() => void pick()}
              >
                <ImageSquare size={22} weight="light" />
                <strong>{file ? file.split("/").at(-1) : "Choose a drawing"}</strong>
                <small>
                  {file
                    ? "Click to choose another"
                    : "An SVG moves best. A PNG works too, with less movement"}
                </small>
              </button>
              {file && (
                <>
                  <Label className="chars-name">
                    Name
                    <Input value={name} disabled={!!busy} onChange={(e) => setName(e.target.value)} />
                  </Label>
                  {!vector && (
                    <Label className="create-approve">
                      <Checkbox
                        checked={redraw}
                        disabled={!!busy}
                        onCheckedChange={(on) => setRedraw(on === true)}
                      />
                      Draw it again as an SVG, so its head and arms can move. It will look a little different
                    </Label>
                  )}
                  <div className="create-ai">
                    <span>Made with</span>
                    {engines}
                    <small>Takes a few minutes, once. Videos use it again at no extra cost.</small>
                  </div>
                </>
              )}
              {progress}
              {!busy && (
                <div className="chars-row">
                  {file && (
                    <Button
                      type="button"
                      className="pill"
                      disabled={!name.trim()}
                      onClick={() =>
                        void run("This takes a few minutes…", () =>
                          Api.NewCharacter(file, name, engine, redraw),
                        )
                      }
                    >
                      Make its moods
                    </Button>
                  )}
                  {!all.some((c) => c.id === "milo") && (
                    <Button
                      type="button"
                      variant="outline"
                      className="pill"
                      onClick={() => void run("Adding Milo…", () => Api.SampleCharacter())}
                    >
                      Try Milo, the sample
                    </Button>
                  )}
                </div>
              )}
            </section>
          ) : (
            <section className="chars-one">
              <div className="chars-row">
                <Input
                  key={one.id + one.name}
                  defaultValue={one.name}
                  aria-label="Name"
                  disabled={!!busy}
                  onBlur={(e) => {
                    const next = e.target.value.trim();
                    if (next && next !== one.name)
                      void run("Saving…", () => Api.RenameCharacter(one.id, next));
                  }}
                />
                {removing ? (
                  <>
                    <span>Your videos keep their copy.</span>
                    <Button
                      type="button"
                      size="sm"
                      variant="destructive"
                      onClick={() =>
                        void run("Removing…", async () => {
                          await Api.RemoveCharacter(one.id);
                          setId("");
                          return undefined;
                        })
                      }
                    >
                      Remove {one.name}
                    </Button>
                    <Button type="button" size="sm" variant="ghost" onClick={() => setRemoving(false)}>
                      Keep
                    </Button>
                  </>
                ) : (
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="ghost"
                    aria-label="Remove this character"
                    disabled={!!busy}
                    onClick={() => setRemoving(true)}
                  >
                    <Trash />
                  </Button>
                )}
              </div>
              <div className="chars-moods">
                {moods
                  .filter((m) => one.moods[m.id])
                  .map((m) => (
                    <button
                      key={m.id}
                      type="button"
                      aria-pressed={mood === m.id}
                      onClick={() => setMood(mood === m.id ? "" : m.id)}
                    >
                      <Figure of={one} mood={m.id} talking />
                      {m.name}
                    </button>
                  ))}
              </div>
              {progress}
              {!busy && !mood && <p className="muted">Click a mood to change it.</p>}
              {!busy && mood && (
                <form
                  className="chars-row"
                  onSubmit={(e) => {
                    e.preventDefault();
                    void run("Drawing this mood again…", () =>
                      Api.ChangeMood(one.id, mood, remark.trim(), engine),
                    );
                  }}
                >
                  <Input
                    value={remark}
                    aria-label="What should change?"
                    placeholder="What should change? For example: arms higher, bigger tears"
                    onChange={(e) => setRemark(e.target.value)}
                  />
                  {engines}
                  <Button type="submit" size="sm" disabled={!remark.trim()}>
                    Redo
                  </Button>
                  {one.moods[mood].art ? (
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => void run("Going back…", () => Api.MoodPicture(one.id, mood, ""))}
                    >
                      Back to the drawing
                    </Button>
                  ) : (
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      title="Shows your picture for this mood. Its mouth does not move"
                      onClick={async () => {
                        const own = await Api.PickDrawing().catch(() => "");
                        if (own) void run("Adding your picture…", () => Api.MoodPicture(one.id, mood, own));
                      }}
                    >
                      Use my picture
                    </Button>
                  )}
                </form>
              )}
            </section>
          )}
          {error && (
            <p role="alert" className="notice error">
              {error}
            </p>
          )}
        </div>
      )}
    </dialog>
  );
}
