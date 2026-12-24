// Characters: upload one drawing, and the AI makes a mood for every feeling.
// Here they are looked at, corrected and removed.
import { ImageSquare, Plus, Trash, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, errorText } from "../lib/api";
import {
  loadCharacters,
  showCharacters,
  useCharacters,
  useCharactersOpen,
  useMoods,
} from "../lib/characters";
import { AgentSelect, useAgents } from "./Agents";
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
  /** What the AI should draw, or change in the drawing it made. */
  const [wish, setWish] = useState("");
  const [picture, setPicture] = useState("");
  /** The name Mascut put in, which gives way to a better one. */
  const [suggested, setSuggested] = useState("");
  const { engine, setEngine, accounts } = useAgents();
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
        setPicture("");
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
  const suggest = (better: string) => {
    setName((n) => (n && n !== suggested ? n : better));
    setSuggested(better);
  };
  const pick = async () => {
    const chosen = await Api.PickDrawing().catch(() => "");
    if (!chosen) return;
    setFile(chosen);
    setPicture("");
    suggest((chosen.split("/").at(-1) ?? "").replace(/\.\w+$/, ""));
  };

  /** Draws from the description, changes the last drawing, or draws a picture again. */
  const draw = () =>
    run(picture ? "Changing it…" : "Drawing it…", async () => {
      const made = await Api.DrawCharacter(wish.trim(), file, engine);
      setFile(made.file);
      setPicture(made.picture);
      suggest(made.name);
      setWish("");
      return undefined;
    });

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
    <AgentSelect
      engine={engine}
      accounts={accounts}
      onEngine={setEngine}
      disabled={!!busy}
      label="Which AI draws the moods"
    />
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
                Describe your character, or give Mascut one drawing of it. The AI makes it explain, point,
                laugh, cry and more, and its mouth follows the voice of your video.
              </p>
              <form
                className="chars-describe"
                onSubmit={(e) => {
                  e.preventDefault();
                  void draw();
                }}
              >
                {picture && <img src={picture} alt="The character as it is drawn now" />}
                <Label className="chars-name">
                  {picture ? "Is it right? Say what to change" : "What does it look like?"}
                  <Textarea
                    value={wish}
                    disabled={!!busy}
                    rows={2}
                    placeholder={
                      picture
                        ? "For example: bigger glasses, and a red scarf"
                        : "For example: a tired robot in a green hoodie, with one bent antenna"
                    }
                    onChange={(e) => setWish(e.target.value)}
                  />
                </Label>
                <div className="chars-row">
                  <Button type="submit" variant="outline" className="pill" disabled={!wish.trim() || !!busy}>
                    {picture ? "Change the drawing" : "Draw it for me"}
                  </Button>
                  {picture && !busy && (
                    <Button
                      type="button"
                      variant="ghost"
                      className="pill"
                      onClick={() => {
                        setFile("");
                        setPicture("");
                        suggest("");
                      }}
                    >
                      Start over
                    </Button>
                  )}
                </div>
              </form>
              {!picture && (
                <button
                  type="button"
                  className="create-file"
                  data-chosen={!!file || undefined}
                  disabled={!!busy}
                  onClick={() => void pick()}
                >
                  <ImageSquare size={22} weight="light" />
                  <strong>{file ? file.split("/").at(-1) : "Or use a drawing of your own"}</strong>
                  <small>
                    {file
                      ? "Click to choose another"
                      : "An SVG moves best. A PNG works too, with less movement"}
                  </small>
                </button>
              )}
              {file && (
                <>
                  <Label className="chars-name">
                    Name
                    <Input value={name} disabled={!!busy} onChange={(e) => setName(e.target.value)} />
                  </Label>
                  {!vector && !busy && (
                    <div className="chars-flat">
                      <p>
                        This is one flat picture, so only the whole body can move. Drawn again from pieces,
                        its head, arms and brows move too, but it will look a little different. You see it
                        before anything else is made.
                      </p>
                      <Button type="button" variant="outline" className="pill" onClick={() => void draw()}>
                        Draw it again so it can move
                      </Button>
                    </div>
                  )}
                </>
              )}
              <div className="create-ai">
                <span>Made with</span>
                {engines}
                <small>Takes a few minutes, once. Videos use it again at no extra cost.</small>
              </div>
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
                          Api.NewCharacter(file, name, engine, false),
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
