// The person's own pictures and clips: chosen for a new video, and their notes
// in a project. The planner reads the notes; the files come before the web.
import { EyeSlash, FilmStrip, FolderOpen, Image as ImageIcon, Images, X } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Api, errorText, type gui, type media } from "../lib/api";
import { RecordButton } from "./RecordDialog";

export type Mine = gui.OwnFile & { use: string; must: boolean; hidden: boolean };

/** Adds files and folders to a list and says what was left out. */
export async function takeIn(list: Mine[], paths: string[]): Promise<{ list: Mine[]; left: string }> {
  const got = await Api.OwnFiles(paths);
  const news = (got.files ?? []).filter((f) => !list.some((m) => m.path === f.path));
  const left = (got.skipped ?? []).map((s) => `${s.name}: ${s.why}`).join(". ");
  return {
    list: [...list, ...news.map((f) => ({ ...f, use: "", must: false, hidden: false }))],
    left: left || (got.files?.length ? "" : "There are no pictures or clips in it."),
  };
}

export function OwnMediaPicker({
  list,
  onAdd,
  onList,
  engineName,
  format,
}: {
  list: Mine[];
  onAdd: (paths: string[]) => void;
  onList: (list: Mine[]) => void;
  engineName: string;
  /** The shape of the video, for recordings. */
  format: string;
}) {
  const pick = (folder: boolean) =>
    void Api.PickOwn(folder)
      .then((paths) => paths?.length && onAdd(paths))
      .catch(() => {});
  const set = (path: string, change: Partial<Mine>) =>
    onList(list.map((m) => (m.path === path ? { ...m, ...change } : m)));
  return (
    <fieldset className="create-part own-media">
      <legend>Your pictures and clips</legend>
      {list.length > 0 && (
        <ul>
          {list.map((m) => (
            <li key={m.path}>
              <span className="own-thumb" data-hidden={m.hidden || undefined}>
                {m.thumb ? <img src={m.thumb} alt="" /> : m.video ? <FilmStrip /> : <ImageIcon />}
              </span>
              <span className="own-name" title={m.path}>
                {m.name}
              </span>
              <Input
                value={m.use}
                aria-label={`When to show ${m.name}`}
                placeholder="When to show it (optional)"
                onChange={(e) => set(m.path, { use: e.target.value, must: !!e.target.value.trim() })}
              />
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-pressed={m.hidden}
                aria-label={`Don't show ${m.name} to the AI`}
                title="Don't show it to the AI. It is placed by its name and what you write"
                onClick={() => set(m.path, { hidden: !m.hidden })}
              >
                <EyeSlash />
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={`Remove ${m.name}`}
                onClick={() => onList(list.filter((x) => x !== m))}
              >
                <X />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <div className="own-add">
        <Button type="button" variant="outline" size="sm" onClick={() => pick(false)}>
          <Images /> Add pictures or clips
        </Button>
        <Button type="button" variant="outline" size="sm" onClick={() => pick(true)}>
          <FolderOpen /> A folder
        </Button>
        <RecordButton format={format} onFiles={onAdd} />
      </div>
      <small>
        {list.length === 0
          ? "Used where the words are about them. You can also drop them here."
          : list.every((m) => m.hidden)
            ? "They stay on this computer. No AI sees them."
            : `Small copies go to ${engineName}, so it knows where they fit. The files stay on this computer.`}
      </small>
    </fieldset>
  );
}

/** What is known about the person's files in a project. */
export function useMediaNotes(dir: string, key: string) {
  const [notes, setNotes] = useState<media.File[]>([]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: key says when to read again
  useEffect(() => {
    Api.MediaNotes(dir)
      .then((l) => setNotes(l ?? []))
      .catch(() => {});
  }, [dir, key]);
  return [notes, setNotes] as const;
}

export function MediaNoteEditor({
  dir,
  note,
  onSaved,
  onClose,
}: {
  dir: string;
  note: media.File;
  onSaved: (l: media.File[]) => void;
  onClose: () => void;
}) {
  const [shows, setShows] = useState(note.shows ?? "");
  const [use, setUse] = useState(note.use ?? "");
  const [must, setMust] = useState(!!note.must);
  const [hidden, setHidden] = useState(!!note.hidden);
  const [error, setError] = useState("");
  return (
    <form
      className="media-note"
      aria-label={`About ${note.name}`}
      onSubmit={(e) => {
        e.preventDefault();
        Api.SetMediaNote(dir, note.id, { shows, use, must, hidden } as gui.MediaNote)
          .then((l) => {
            onSaved(l ?? []);
            onClose();
          })
          .catch((err) => setError(errorText(err)));
      }}
    >
      <strong>{note.name}</strong>
      <label htmlFor="note-shows">
        What it shows
        <Textarea
          id="note-shows"
          rows={3}
          value={shows}
          placeholder="The AI writes this when it first needs the file. You can write it yourself."
          onChange={(e) => setShows(e.target.value)}
        />
      </label>
      <label htmlFor="note-use">
        When to show it
        <Input
          id="note-use"
          value={use}
          placeholder="When I talk about…"
          onChange={(e) => setUse(e.target.value)}
        />
      </label>
      <label className="media-note-check">
        <input type="checkbox" checked={must} onChange={(e) => setMust(e.target.checked)} />
        The video has to show it
      </label>
      <label className="media-note-check">
        <input type="checkbox" checked={hidden} onChange={(e) => setHidden(e.target.checked)} />
        Don't show it to the AI
      </label>
      {error && <p className="notice error">{error}</p>}
      <div>
        <Button type="submit" size="sm">
          Save
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={onClose}>
          Cancel
        </Button>
      </div>
    </form>
  );
}
