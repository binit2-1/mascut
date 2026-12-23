// What goes next to the video: thumbnails, titles, description, tags,
// subtitles. Everything can be changed and copied. Nothing is posted.
import { Copy, FolderOpen, Image, PencilSimple, Sparkle, X } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { ClipboardSetText, EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, errorText, type gui, publish } from "../lib/api";
import { AgentSelect, useAgents } from "./Agents";

export default function PublishDialog({
  dir,
  onOpen,
  onClose,
}: {
  dir: string;
  onOpen: (dir: string) => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const { engine, setEngine, accounts, name } = useAgents();
  const [kit, setKit] = useState<publish.Ready | null>(null);
  const [tags, setTags] = useState(""); // as typed, commas and all
  const [thumbs, setThumbs] = useState<gui.Thumb[]>([]);
  const [words, setWords] = useState("");
  const [change, setChange] = useState("");
  const [picture, setPicture] = useState("");
  const [busy, setBusy] = useState("");
  const [copied, setCopied] = useState("");
  const [error, setError] = useState("");

  const show = (k: publish.Ready | null) => {
    setKit(k);
    setTags((k?.tags ?? []).join(", "));
  };
  // biome-ignore lint/correctness/useExhaustiveDependencies: once per video
  useEffect(() => {
    dialog.current?.showModal();
    Api.PublishKit(dir)
      .then((k) => show(k ?? null))
      .catch((e) => setError(errorText(e)));
    Api.Thumbnails(dir)
      .then((t) => setThumbs(t ?? []))
      .catch((e) => setError(errorText(e)));
    return EventsOn("publish:event", (e: { kind: string; text: string }) => {
      if (e.kind === "step") setBusy(e.text);
    });
  }, [dir]);

  const work = async (what: string, job: () => Promise<void>) => {
    setBusy(what);
    setError("");
    try {
      await job();
    } catch (e) {
      const msg = errorText(e);
      if (!/context canceled|stopped/.test(msg)) setError(msg);
    } finally {
      setBusy("");
    }
  };
  const write = () =>
    work("Writing titles and description", async () => {
      show(await Api.MakeKit(dir, engine, change));
      setChange("");
    });
  const draw = () =>
    work("Drawing thumbnails", async () => {
      const o = publish.ThumbOptions.createFrom({ Engine: engine, Words: words, Picture: picture });
      setThumbs((await Api.MakeThumbnails(dir, o)) ?? []);
    });
  const save = (next: Partial<publish.Kit>) => {
    if (!kit) return;
    Api.SaveKit(dir, publish.Kit.createFrom({ ...kit, ...next }))
      .then(show)
      .catch((e) => setError(errorText(e)));
  };
  const copy = async (what: string, text: string) => {
    if (await ClipboardSetText(text).catch(() => false)) setCopied(what);
    else setError("The text could not be copied. Mark it and press Ctrl+C.");
  };
  const copyButton = (what: string, text: string) => (
    <Button
      type="button"
      variant="ghost"
      size="sm"
      aria-label={`Copy ${what}`}
      onClick={() => void copy(what, text)}
    >
      <Copy /> {copied === what ? "Copied" : "Copy"}
    </Button>
  );

  return (
    <dialog
      ref={dialog}
      className="np-dialog publish"
      aria-labelledby="publish-title"
      onClose={onClose}
      onCancel={(e) => {
        if (busy) e.preventDefault();
      }}
    >
      <header className="np-head">
        <h2 id="publish-title">Ready to publish</h2>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          aria-label="Close"
          disabled={!!busy}
          onClick={onClose}
        >
          <X />
        </Button>
      </header>
      <div className="publish-body">
        <p className="muted">
          Mascut prepares everything for you to copy. It never posts anything.
          <AgentSelect engine={engine} accounts={accounts} onEngine={setEngine} disabled={!!busy} />
        </p>
        {error && (
          <p role="alert" className="notice error">
            {error}
          </p>
        )}
        {busy && (
          <p role="status" className="publish-busy">
            {busy}…
            <Button type="button" variant="outline" size="sm" onClick={() => void Api.StopAgent()}>
              Stop
            </Button>
          </p>
        )}

        <section>
          <h3>Thumbnail</h3>
          {thumbs.length > 0 && (
            <ul className="thumbs">
              {thumbs.map((t) => (
                <li key={t.dir}>
                  <img src={t.data} alt={`Thumbnail: ${t.words}`} />
                  <div>
                    <Button type="button" variant="outline" size="sm" onClick={() => onOpen(t.dir)}>
                      <PencilSimple /> Edit
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => void Api.RevealFile(t.picture)}
                    >
                      <FolderOpen /> Show file
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}
          <div className="publish-row">
            <Input
              value={words}
              disabled={!!busy}
              aria-label="Words on the thumbnail"
              placeholder="Your own 2 to 4 words, or leave it to the AI"
              onChange={(e) => setWords(e.target.value)}
            />
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={!!busy}
              title={picture || "Use a picture of yours"}
              onClick={() =>
                void Api.PickDrawing()
                  .then((f) => setPicture(f))
                  .catch(() => {})
              }
            >
              <Image /> {picture ? picture.split(/[\\/]/).pop() : "My picture"}
            </Button>
            <Button type="button" size="sm" disabled={!!busy} onClick={() => void draw()}>
              {thumbs.length ? "Make three new ones" : "Make three"}
            </Button>
          </div>
          {thumbs.length > 0 && <small>New ones replace these, also if you edited them.</small>}
        </section>

        <section>
          <h3>Titles, description and tags</h3>
          {kit && (
            <div className="kit">
              {kit.titles.map((t, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: always the same three places
                <div className="publish-row" key={i}>
                  <Input
                    value={t}
                    maxLength={100}
                    aria-label={`Title ${i + 1}`}
                    onChange={(e) =>
                      setKit(
                        publish.Ready.createFrom({
                          ...kit,
                          titles: kit.titles.map((x, k) => (k === i ? e.target.value : x)),
                        }),
                      )
                    }
                    onBlur={() => save({})}
                  />
                  {copyButton(`title ${i + 1}`, t)}
                </div>
              ))}
              <label htmlFor="kit-description">
                Description
                {copyButton("description", kit.full)}
              </label>
              <Textarea
                id="kit-description"
                rows={5}
                value={kit.description}
                onChange={(e) => setKit(publish.Ready.createFrom({ ...kit, description: e.target.value }))}
                onBlur={() => save({})}
              />
              <details>
                <summary>With chapters and credits, as it is copied</summary>
                <pre>{kit.full}</pre>
              </details>
              <label htmlFor="kit-tags">
                Tags
                {copyButton("tags", tags)}
              </label>
              <Input
                id="kit-tags"
                value={tags}
                onChange={(e) => setTags(e.target.value)}
                onBlur={() =>
                  save({
                    tags: tags
                      .split(",")
                      .map((t) => t.trim())
                      .filter(Boolean),
                  })
                }
              />
              {(kit.notes ?? []).map((n) => (
                <p className="notice" key={n}>
                  {n}
                </p>
              ))}
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void Api.RevealFile(`${kit.dir}/kit.json`)}
              >
                <FolderOpen /> Show the files{kit.subtitles ? ", with subtitles" : ""}
              </Button>
            </div>
          )}
          <div className="publish-row">
            {kit && (
              <Input
                value={change}
                disabled={!!busy}
                aria-label="What should be different?"
                placeholder="What should be different? “Funnier titles”"
                onChange={(e) => setChange(e.target.value)}
              />
            )}
            <Button type="button" size="sm" disabled={!!busy} onClick={() => void write()}>
              <Sparkle /> {kit ? "Write again" : `Let ${name} write them`}
            </Button>
          </div>
        </section>
      </div>
    </dialog>
  );
}
