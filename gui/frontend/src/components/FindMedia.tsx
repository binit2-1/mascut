// Search other sites for photos, GIFs, stickers and videos. One click
// downloads the item into the project and puts it on the video.
import { CircleNotch, FilmStrip, Info, MagnifyingGlass, Plus, Stack } from "@phosphor-icons/react";
import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, type gui } from "../lib/api";
import type { Playhead } from "../lib/playhead";

type Kind = "photo" | "gif" | "sticker" | "video";

const kinds: [Kind, string][] = [
  ["photo", "Photos"],
  ["gif", "GIFs"],
  ["sticker", "Stickers"],
  ["video", "Videos"],
];
const sources: Record<Kind, [string, string][]> = {
  photo: [
    ["", "All free sources"],
    ["unsplash", "Unsplash"],
    ["pexels", "Pexels"],
    ["pixabay", "Pixabay"],
    ["wikipedia", "Wikipedia"],
    ["wikimedia", "Wikimedia"],
    ["openverse", "Openverse"],
    ["web", "Whole internet"],
  ],
  gif: [["", "Giphy"]],
  sticker: [["", "Giphy"]],
  video: [
    ["", "All free sources"],
    ["pexels", "Pexels"],
    ["pixabay", "Pixabay"],
    ["wikimedia", "Wikimedia"],
  ],
};

export default function FindMedia({
  dir,
  playhead,
  onAdded,
}: {
  dir: string;
  playhead: Playhead;
  onAdded: (r: gui.EditResult) => void;
}) {
  const [query, setQuery] = useState("");
  const [kind, setKind] = useState<Kind>("photo");
  const [source, setSource] = useState("");
  const [found, setFound] = useState<gui.FoundMedia | null>(null);
  const [searching, setSearching] = useState(false);
  const [adding, setAdding] = useState("");
  const [error, setError] = useState("");
  const latest = useRef(0);

  const search = async (k: Kind, s: string) => {
    if (!query.trim()) return;
    const mine = ++latest.current;
    setSearching(true);
    setError("");
    try {
      const f = await Api.FindMedia(query, k, s);
      if (mine === latest.current) setFound(f);
    } catch (e) {
      if (mine === latest.current) setError(errorText(e));
    } finally {
      if (mine === latest.current) setSearching(false);
    }
  };
  const add = async (item: gui.FoundItem, over: boolean) => {
    if (adding) return;
    setAdding(item.ref);
    setError("");
    try {
      onAdded(await Api.AddFound(dir, item.ref, playhead.time, over));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setAdding("");
    }
  };

  const giphy = kind === "gif" || kind === "sticker";
  const items = found?.items ?? [];
  return (
    <section className="bin find" aria-label="Find media online">
      <form
        className="find-form"
        onSubmit={(e) => {
          e.preventDefault();
          void search(kind, source);
        }}
      >
        <span className="bin-search-wrap">
          <MagnifyingGlass size={13} aria-hidden="true" />
          <Input
            className="bin-search"
            type="search"
            placeholder="What do you need?"
            aria-label="Search for media online"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </span>
        <Button type="submit" size="sm" disabled={!query.trim() || searching}>
          {searching ? "Searching…" : "Search"}
        </Button>
      </form>
      <fieldset className="find-kinds" aria-label="Kind">
        {kinds.map(([id, name]) => (
          <button
            key={id}
            type="button"
            aria-pressed={kind === id}
            onClick={() => {
              setKind(id);
              setSource("");
              setFound(null);
              void search(id, "");
            }}
          >
            {name}
          </button>
        ))}
      </fieldset>
      {sources[kind].length > 1 && (
        <NativeSelect
          size="sm"
          value={source}
          aria-label="Where to search"
          onChange={(e) => {
            setSource(e.target.value);
            setFound(null);
            // Each search of the whole internet costs, so it waits for the button.
            if (e.target.value !== "web") void search(kind, e.target.value);
          }}
        >
          {sources[kind].map(([id, name]) => (
            <NativeSelectOption key={id} value={id}>
              {name}
            </NativeSelectOption>
          ))}
        </NativeSelect>
      )}
      {source === "web" && (
        <p className="find-note">
          <Info size={14} /> These pictures belong to someone. Check that you may use one before you publish.
        </p>
      )}
      {giphy && <p className="find-giphy">Powered by GIPHY</p>}
      {error && (
        <p role="alert" className="find-note bad">
          {error}
        </p>
      )}
      <ul className="bin-grid" aria-busy={searching}>
        {items.map((m) => (
          <li key={m.ref} className="bin-tile" data-adding={adding === m.ref || undefined}>
            <button
              type="button"
              className="bin-thumb"
              disabled={!!adding}
              title={`Add ${m.title || "this"} at the playhead`}
              onClick={() => void add(m, kind === "sticker")}
            >
              {m.preview ? (
                <img src={m.preview} alt={m.title} loading="lazy" draggable={false} />
              ) : (
                <FilmStrip size={24} />
              )}
              {kind === "video" && <FilmStrip className="bin-kind" size={13} weight="fill" />}
              <span className="bin-add" aria-hidden="true">
                {adding === m.ref ? (
                  <CircleNotch size={14} weight="bold" className="spin" />
                ) : (
                  <Plus size={14} weight="bold" />
                )}
              </span>
            </button>
            {kind !== "sticker" && (
              <button
                type="button"
                className="bin-over"
                disabled={!!adding}
                title="Add on top of the current clip"
                aria-label={`Add ${m.title || "this"} on top`}
                onClick={() => void add(m, true)}
              >
                <Stack size={14} weight="bold" />
              </button>
            )}
            <button
              type="button"
              className="bin-name find-by"
              title={`${m.title}\n${m.author}\n${m.license}\nOpen its page`}
              onClick={() => void Api.OpenFoundPage(m.ref)}
            >
              {m.unknown && !giphy ? "License unknown · " : ""}
              {m.author || m.source}
              {m.author && !m.author.includes(m.source) && !giphy && source === "" ? `, ${m.source}` : ""}
            </button>
          </li>
        ))}
      </ul>
      {found && (
        <>
          {found.noKey.length > 0 && (
            <p className="find-note">
              {found.noKey.join(", ")} {found.noKey.length > 1 ? "need a key" : "needs a key"}. Add it in
              Preferences.
            </p>
          )}
          {found.failed.map((f) => (
            <p key={f} className="find-note">
              {f}.
            </p>
          ))}
          {items.length === 0 && found.noKey.length === 0 && found.failed.length === 0 && (
            <p className="muted bin-empty">Nothing found. Try fewer or simpler words.</p>
          )}
        </>
      )}
    </section>
  );
}
