// Films a website, the person's own project, a program or the screen. The
// result is a file of theirs, used like any other picture or clip.
import { AppWindow, Browser, Code, Desktop, FolderOpen, VideoCamera, X } from "@phosphor-icons/react";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, errorText, type gui } from "../lib/api";
import { fileName } from "../lib/drop";

const ways = [
  { id: "web", name: "A website", hint: "Mascut opens and uses it", icon: Browser },
  { id: "project", name: "My project", hint: "Started, filmed, stopped again", icon: Code },
  { id: "app", name: "A program", hint: "On a screen nobody sees", icon: AppWindow },
  { id: "screen", name: "My screen", hint: "You do it, Mascut films", icon: Desktop },
] as const;

export function RecordButton({
  format,
  onFiles,
  label = "Record something",
}: {
  format: string;
  onFiles: (paths: string[]) => void;
  label?: string;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button type="button" variant="outline" size="sm" onClick={() => setOpen(true)}>
        <VideoCamera /> {label}
      </Button>
      {open &&
        // Outside the form of the window it was opened from.
        createPortal(
          <RecordDialog format={format} onFiles={onFiles} onClose={() => setOpen(false)} />,
          document.body,
        )}
    </>
  );
}

function RecordDialog({
  format,
  onFiles,
  onClose,
}: {
  format: string;
  onFiles: (paths: string[]) => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [what, setWhat] = useState<string>("web");
  const [url, setUrl] = useState("");
  const [mine, setMine] = useState(false);
  const [folder, setFolder] = useState("");
  const [run, setRun] = useState("");
  const [steps, setSteps] = useState("");
  const [still, setStill] = useState(false);
  const [seconds, setSeconds] = useState(8);
  const [can, setCan] = useState<gui.RecordWays | null>(null);
  const [busy, setBusy] = useState(false);
  const [doing, setDoing] = useState("");
  const [error, setError] = useState("");
  const take = useRef(onFiles); // the video may change while it is filmed
  take.current = onFiles;

  useEffect(() => {
    dialog.current?.showModal();
    Api.RecordWays()
      .then(setCan)
      .catch(() => {});
    return EventsOn("record:event", (s: string) => setDoing(s));
  }, []);

  const start = async (e: FormEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setBusy(true);
    setError("");
    setDoing("Getting ready");
    try {
      const files = await Api.Record({
        what,
        url: what === "web" || what === "project" ? url : "",
        mine,
        folder: what === "web" || what === "screen" ? "" : folder,
        run: what === "project" || what === "app" ? run : "",
        steps: what === "screen" ? "" : steps,
        still,
        seconds: what === "screen" ? seconds : 0,
        format,
      } as gui.Recording);
      take.current(files ?? []);
      onClose();
    } catch (err) {
      setError(errorText(err));
      setBusy(false);
    }
  };
  const close = () => {
    if (busy) void Api.StopRecording();
    else onClose();
  };
  const blocked = what === "app" ? (can?.hidden ?? "") : "";
  const ready =
    !blocked &&
    (what === "web"
      ? !!url.trim()
      : what === "project"
        ? !!(folder || url.trim())
        : what !== "app" || !!run.trim());

  return (
    <dialog
      ref={dialog}
      className="np-dialog audio-drop record"
      aria-labelledby="record-title"
      onClose={onClose}
      onCancel={(e) => {
        if (busy) e.preventDefault();
      }}
    >
      <form onSubmit={(e) => void start(e)}>
        <header className="np-head">
          <h2 id="record-title">What should be recorded?</h2>
          {!busy && (
            <Button type="button" variant="ghost" size="icon-xs" aria-label="Close" onClick={close}>
              <X />
            </Button>
          )}
        </header>
        <div className="audio-drop-body">
          <div className="audio-uses record-ways">
            {ways.map(({ id, name, hint, icon: Icon }) => (
              <button
                key={id}
                type="button"
                disabled={busy}
                aria-pressed={what === id}
                onClick={() => {
                  setWhat(id);
                  setError("");
                }}
              >
                <Icon size={22} weight="light" />
                <strong>{name}</strong>
                <small>{hint}</small>
              </button>
            ))}
          </div>
          <fieldset className="record-fields" disabled={busy}>
            {(what === "project" || what === "app") && (
              <div className="record-folder">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    void Api.PickFolder()
                      .then((d) => d && setFolder(d))
                      .catch(() => {})
                  }
                >
                  <FolderOpen /> {folder ? fileName(folder) : "Choose the folder"}
                </Button>
                <Input
                  value={run}
                  aria-label="How it is started"
                  placeholder={
                    what === "app" ? "Command that starts it" : "Start command (found by itself if empty)"
                  }
                  onChange={(e) => setRun(e.target.value)}
                />
              </div>
            )}
            {(what === "web" || what === "project") && (
              <Input
                value={url}
                aria-label="Address"
                placeholder={
                  what === "web" ? "https://…" : "Page to open, if it runs already or opens somewhere else"
                }
                onChange={(e) => setUrl(e.target.value)}
              />
            )}
            {what !== "screen" && !blocked && (
              <label htmlFor="record-steps">
                What happens, one step a line (optional)
                <Textarea
                  id="record-steps"
                  rows={4}
                  value={steps}
                  placeholder={
                    what === "app"
                      ? 'click "640,360"\ntype "hello" at "640,360"\npress Enter\nwait 1'
                      : 'click "Sign in"\ntype "me@example.com" into "E-mail"\nscroll to "Pricing"\nmark "19 dollars"\nwait 1'
                  }
                  onChange={(e) => setSteps(e.target.value)}
                />
                <small>
                  {what === "app"
                    ? "Places are pixels from the top left. Record a picture first to see them."
                    : still
                      ? "The picture is taken after the last step."
                      : "Without steps, it looks slowly down the page."}
                </small>
              </label>
            )}
            {what === "screen" && (
              <p className="muted">
                {can?.asks
                  ? "Your system asks which window or screen it may be. Only that is recorded."
                  : "Your whole screen is recorded. Close what nobody should see first."}
              </p>
            )}
            {blocked && <p className="notice">{blocked}</p>}
            <div className="record-row">
              <fieldset className="find-kinds" aria-label="Picture or clip">
                <button type="button" aria-pressed={!still} onClick={() => setStill(false)}>
                  A clip
                </button>
                <button type="button" aria-pressed={still} onClick={() => setStill(true)}>
                  A picture
                </button>
              </fieldset>
              {what === "screen" && !still && (
                <label className="record-seconds" htmlFor="record-seconds">
                  <Input
                    id="record-seconds"
                    type="number"
                    min={1}
                    max={40}
                    value={seconds}
                    onChange={(e) => setSeconds(Number(e.target.value))}
                  />
                  seconds
                </label>
              )}
              {what === "web" && (
                <label className="media-note-check">
                  <input type="checkbox" checked={mine} onChange={(e) => setMine(e.target.checked)} />
                  It is my own website
                </label>
              )}
            </div>
          </fieldset>
          {busy && <p aria-live="polite">{doing}…</p>}
          {error && (
            <p role="alert" className="notice error">
              {error}
            </p>
          )}
        </div>
        <footer className="np-foot">
          {busy ? (
            <Button type="button" variant="outline" onClick={close}>
              Stop
            </Button>
          ) : (
            <Button type="submit" className="pill" disabled={!ready}>
              {still ? "Take the picture" : "Record"}
            </Button>
          )}
        </footer>
      </form>
    </dialog>
  );
}
