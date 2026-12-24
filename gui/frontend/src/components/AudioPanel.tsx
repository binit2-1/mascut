// The Audio panel: levels, the library of sound effects and the music finder.
import {
  ArrowsInLineHorizontal,
  CircleNotch,
  CursorClick,
  Info,
  MagnifyingGlass,
  Notepad,
  Pause,
  Play,
  Plus,
  Trash,
  UploadSimple,
} from "@phosphor-icons/react";
import { type ReactNode, useCallback, useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, type gui } from "../lib/api";
import type { EditInput, PPlan } from "../lib/editor";
import { useListen } from "../lib/listen";
import type { Playhead } from "../lib/playhead";

type Props = {
  dir: string;
  plan: PPlan;
  playhead: Playhead;
  playing: boolean;
  onEdit: (e: EditInput) => void;
  onSaved: (r: gui.EditResult) => void;
  onSetup: () => void;
  /** Asks what a file of the person is and adds it. */
  onFile: (file: string, as: string) => void;
};

const clock = (s: number) =>
  s < 10 ? `${s.toFixed(1)} s` : `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;

export default function AudioPanel(p: Props) {
  const [tab, setTab] = useState<"sound" | "music">("sound");
  const [error, setError] = useState("");
  const player = useListen(setError);
  const { stop } = player;
  useEffect(() => {
    if (p.playing) stop(); // the video itself is playing
  }, [p.playing, stop]);
  const [busy, setBusy] = useState("");
  const save = async (id: string, change: () => Promise<gui.EditResult>) => {
    if (busy) return;
    setBusy(id);
    setError("");
    try {
      p.onSaved(await change());
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy("");
    }
  };
  const parts = { ...p, player, busy, save, setError };
  return (
    <section className="audio-panel" aria-label="Audio">
      <Button type="button" variant="outline" className="add-main" onClick={p.onSetup}>
        <Notepad size={16} /> Script & voice
      </Button>
      {!!(p.plan.audio as { transcript?: string } | undefined)?.transcript && (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          disabled={busy !== ""}
          title="Takes too long pauses out of the voice. Pictures and faces move along. A pause written as ... stays longer"
          onClick={() => void save("pauses", () => Api.ShortenPauses(p.dir))}
        >
          <ArrowsInLineHorizontal size={14} /> Shorten the pauses in the voice
        </Button>
      )}
      <Mixer {...p} />
      <fieldset className="find-kinds" aria-label="What to add">
        <button type="button" aria-pressed={tab === "sound"} onClick={() => setTab("sound")}>
          Sound effects
        </button>
        <button type="button" aria-pressed={tab === "music"} onClick={() => setTab("music")}>
          Music
        </button>
      </fieldset>
      {error && (
        <p role="alert" className="find-note bad">
          {error}
        </p>
      )}
      {tab === "sound" ? <Sounds {...parts} /> : <Music {...parts} />}
    </section>
  );
}

function Mixer({ plan, onEdit }: Props) {
  return (
    <div className="insp mixer">
      <Label htmlFor="mixer-music">
        Music
        <NativeSelect
          id="mixer-music"
          value={plan.audio?.music ?? ""}
          onChange={(e) => onEdit({ op: "mix", field: "music", value: e.target.value })}
        >
          <NativeSelectOption value="">No music</NativeSelectOption>
          {Object.entries(plan.assets ?? {})
            .filter(([id, a]) => a.kind === "audio" && !id.startsWith("sfx-"))
            .map(([id]) => (
              <NativeSelectOption key={id} value={id}>
                {id}
              </NativeSelectOption>
            ))}
        </NativeSelect>
      </Label>
      {(
        [
          ["Narration", "narrationGain", 1],
          ["Music", "musicGain", 0.14],
        ] as const
      ).map(([label, field, fallback]) => {
        const now = plan.audio?.[field] ?? fallback;
        return (
          <Label key={field} htmlFor={`mixer-${field}`}>
            {label} %
            <Input
              id={`mixer-${field}`}
              key={now}
              type="number"
              min={0}
              max={100}
              defaultValue={Math.round(now * 100)}
              onBlur={(e) => {
                const value = e.target.valueAsNumber / 100;
                if (value >= 0 && value <= 1 && value !== Math.round(now * 100) / 100)
                  onEdit({ op: "mix", field, value });
              }}
            />
          </Label>
        );
      })}
    </div>
  );
}

type Parts = Props & {
  player: ReturnType<typeof useListen>;
  busy: string;
  save: (id: string, change: () => Promise<gui.EditResult>) => Promise<void>;
  setError: (message: string) => void;
};

function Row({
  id,
  name,
  note,
  source,
  add,
  title,
  used,
  children,
  player,
  busy,
}: Pick<Parts, "player" | "busy"> & {
  id: string;
  name: string;
  note: string;
  source: () => Promise<string>;
  add: () => void;
  title: string;
  used?: boolean;
  children?: ReactNode;
}) {
  const on = player.playing === id;
  return (
    <li data-used={used || undefined}>
      <button
        type="button"
        className="audio-play"
        aria-label={on ? `Stop ${name}` : `Listen to ${name}`}
        onClick={() => void player.listen(id, source)}
      >
        {on ? <Pause size={13} weight="fill" /> : <Play size={13} weight="fill" />}
      </button>
      <span className="audio-name">
        <strong>{name}</strong>
        <small>{note}</small>
      </span>
      {children}
      <button
        type="button"
        className="audio-add"
        disabled={!!busy}
        aria-label={title}
        title={title}
        onClick={add}
      >
        {busy === id ? <CircleNotch size={14} className="spin" /> : <Plus size={14} weight="bold" />}
      </button>
    </li>
  );
}

function Search({
  value,
  label,
  onChange,
  onOnline,
  searching,
}: {
  value: string;
  label: string;
  onChange: (q: string) => void;
  onOnline?: () => void;
  searching: boolean;
}) {
  return (
    <form
      className="find-form"
      onSubmit={(e) => {
        e.preventDefault();
        onOnline?.();
      }}
    >
      <span className="bin-search-wrap">
        <MagnifyingGlass size={13} aria-hidden="true" />
        <Input
          className="bin-search"
          type="search"
          placeholder={label}
          aria-label={label}
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      </span>
      {onOnline && (
        <Button
          type="submit"
          size="sm"
          variant="outline"
          disabled={!value.trim() || searching}
          title="Search free sources on the internet"
        >
          {searching ? "Searching…" : "Online"}
        </Button>
      )}
    </form>
  );
}

function useOnline(kind: "sound" | "music", setError: (m: string) => void) {
  const [found, setFound] = useState<gui.FoundMedia | null>(null);
  const [searching, setSearching] = useState(false);
  const latest = useRef(0);
  const clear = () => {
    latest.current++;
    setFound(null);
    setSearching(false);
  };
  const search = async (query: string) => {
    if (!query.trim()) return;
    const mine = ++latest.current;
    setSearching(true);
    setError("");
    try {
      const f = await Api.FindAudio(query, kind);
      if (mine === latest.current) setFound(f);
    } catch (e) {
      if (mine === latest.current) setError(errorText(e));
    } finally {
      if (mine === latest.current) setSearching(false);
    }
  };
  return { found, searching, search, clear };
}

function Online({ found, p, use }: { found: gui.FoundMedia; p: Parts; use: (ref: string) => void }) {
  return (
    <>
      <h4>Online</h4>
      <ul className="audio-list">
        {found.items.map((m) => (
          <Row
            key={m.ref}
            id={m.ref}
            name={m.title}
            note={`${m.seconds ? `${clock(m.seconds)}, ` : ""}${m.author || m.source}, ${m.license}`}
            source={async () => m.preview}
            add={() => use(m.ref)}
            title={`Use ${m.title}`}
            player={p.player}
            busy={p.busy}
          >
            <button
              type="button"
              className="audio-more"
              aria-label={`Open the page of ${m.title}`}
              onClick={() => void Api.OpenFoundPage(m.ref)}
            >
              <Info size={14} />
            </button>
          </Row>
        ))}
      </ul>
      {found.items.length === 0 && found.failed.length === 0 && (
        <p className="find-note">Nothing found online. Try fewer or simpler words.</p>
      )}
      {found.failed.map((f) => (
        <p key={f} className="find-note">
          {f}.
        </p>
      ))}
    </>
  );
}

function Sounds(p: Parts) {
  const [query, setQuery] = useState("");
  const [groups, setGroups] = useState<gui.SoundGroup[]>([]);
  const online = useOnline("sound", p.setError);
  const { setError } = p;
  const load = useCallback(
    (q: string) =>
      Api.SoundLibrary(q)
        .then((g) => setGroups(g ?? []))
        .catch((e) => setError(errorText(e))),
    [setError],
  );
  // The plan changes when a file was dropped, which may be in the library now.
  // biome-ignore lint/correctness/useExhaustiveDependencies: p.plan says when to look again
  useEffect(() => void load(query), [query, load, p.plan]);
  const add = (id: string) => void p.save(id, () => Api.AddSound(p.dir, id, p.playhead.time));
  return (
    <>
      <Search
        value={query}
        label="What happens?"
        searching={online.searching}
        onChange={(q) => {
          setQuery(q);
          online.clear();
        }}
        onOnline={p.plan.ownOnly ? undefined : () => void online.search(query)}
      />
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onClick={() =>
          void Api.PickAudio()
            .then((f) => f && p.onFile(f, "sound"))
            .catch((e) => p.setError(errorText(e)))
        }
      >
        <UploadSimple size={14} /> Add your own
      </Button>
      {Object.values(p.plan.assets ?? {}).some((a) => a.spots?.some((s) => s.click)) && (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          title="A mouse click on every click you see in a recording"
          onClick={() => void p.save("clicks", () => Api.ClickSounds(p.dir))}
        >
          <CursorClick size={14} /> Click sounds for the recordings
        </Button>
      )}
      {groups.map((g) => (
        <div key={g.id}>
          <h4 title={g.when}>{g.name}</h4>
          <ul className="audio-list">
            {g.sounds.map((s) => (
              <Row
                key={s.id}
                id={s.id}
                name={s.name}
                note={clock(s.len)}
                source={() => Api.SoundData(s.id)}
                add={() => add(s.id)}
                title={`Add ${s.name} at the playhead`}
                player={p.player}
                busy={p.busy}
              >
                {s.own && (
                  <button
                    type="button"
                    className="audio-more"
                    aria-label={`Remove ${s.name} from your library`}
                    title="Remove from your library. Videos that use it keep it."
                    onClick={() =>
                      void Api.ForgetSound(s.id)
                        .then(() => load(query))
                        .catch((e) => p.setError(errorText(e)))
                    }
                  >
                    <Trash size={14} />
                  </button>
                )}
              </Row>
            ))}
          </ul>
        </div>
      ))}
      {groups.length === 0 && <p className="find-note">Nothing in the library fits. Try other words.</p>}
      {online.found && <Online found={online.found} p={p} use={add} />}
    </>
  );
}

function Music(p: Parts) {
  const [query, setQuery] = useState("");
  const [list, setList] = useState<gui.SongList | null>(null);
  const online = useOnline("music", p.setError);
  const { dir, setError } = p;
  useEffect(() => {
    let gone = false;
    Api.Songs(dir, query)
      .then((l) => !gone && setList(l))
      .catch((e) => !gone && setError(errorText(e)));
    return () => {
      gone = true;
    };
  }, [dir, query, setError]);
  if (p.plan.ownOnly)
    return (
      <p className="find-note">
        This video uses nothing from the internet. Drop a song of your own anywhere in the window.
      </p>
    );
  const use = (id: string) => void p.save(id, () => Api.SetMusic(p.dir, id));
  return (
    <>
      <fieldset className="audio-moods" aria-label="Mood">
        {(list?.moods ?? []).map((m) => (
          <button
            key={m}
            type="button"
            aria-pressed={list?.mood === m}
            onClick={() => {
              setQuery(m);
              online.clear();
            }}
          >
            {m}
          </button>
        ))}
      </fieldset>
      <Search
        value={query}
        label="Mood or name"
        searching={online.searching}
        onChange={(q) => {
          setQuery(q);
          online.clear();
        }}
        onOnline={() => void online.search(query)}
      />
      <p className="find-note">
        {query ? "" : "These should fit this video. "}Free for any video, also on a channel that earns money.
        Added quietly under the voice.
      </p>
      <ul className="audio-list">
        {(list?.songs ?? []).map((s) => (
          <Row
            key={s.id}
            id={`song:${s.id}`}
            name={s.title}
            note={`${s.artist}, ${clock(s.len)}, ${s.moods.join(", ")}${s.steady ? ", steady" : ""}`}
            source={async () => s.url}
            add={() => use(`song:${s.id}`)}
            title={`Use ${s.title} as the music`}
            used={p.plan.audio?.music === `song-${s.id}`}
            player={p.player}
            busy={p.busy}
          />
        ))}
      </ul>
      {list?.songs.length === 0 && (
        <p className="find-note">No song fits. Choose a mood, or search online.</p>
      )}
      {online.found && <Online found={online.found} p={p} use={use} />}
    </>
  );
}
