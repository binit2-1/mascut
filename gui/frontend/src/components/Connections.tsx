// Keys for outside services. The page can save, check and remove a key, but
// never sees one again after it is saved.
import { ArrowSquareOut, CheckCircle, Circle } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Api, errorText, type gui } from "../lib/api";

function Row({ c, onSaved }: { c: gui.Connection; onSaved: (all: gui.Connection[]) => void }) {
  const [open, setOpen] = useState(false);
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState("");
  const [said, setSaid] = useState<{ text: string; bad?: boolean } | null>(null);

  const run = async (what: string, fn: () => Promise<string>) => {
    setBusy(what);
    setSaid(null);
    try {
      const text = await fn();
      setSaid(text ? { text } : null);
    } catch (e) {
      setSaid({ text: errorText(e), bad: true });
    } finally {
      setBusy("");
    }
  };
  const save = () =>
    run("save", async () => {
      onSaved(await Api.SaveKey(c.id, key.trim()));
      setKey("");
      setOpen(false);
      return Api.CheckKey(c.id);
    });

  return (
    <li className="conn">
      {c.set ? (
        <CheckCircle size={18} weight="fill" className="ok" aria-label="Has a key" />
      ) : (
        <Circle size={18} className="muted" aria-label="No key yet" />
      )}
      <div className="conn-what">
        <strong>{c.name}</strong>
        <span>{c.gives}</span>
        <small>{c.cost}</small>
      </div>
      <div className="conn-do">
        {c.set && !open && (
          <>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={!!busy}
              onClick={() => run("check", () => Api.CheckKey(c.id))}
            >
              {busy === "check" ? "Checking…" : "Check"}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={!!busy}
              onClick={() =>
                run("remove", async () => {
                  onSaved(await Api.SaveKey(c.id, ""));
                  return "Removed.";
                })
              }
            >
              Remove
            </Button>
          </>
        )}
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={!!busy}
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          {open ? "Cancel" : c.set ? "Change key" : "Add key"}
        </Button>
      </div>
      {open && (
        <form
          className="conn-key"
          onSubmit={(e) => {
            e.preventDefault();
            if (key.trim()) void save();
          }}
        >
          <Input
            type="password"
            autoComplete="off"
            autoFocus
            value={key}
            placeholder={`Paste your ${c.name} key`}
            aria-label={`${c.name} key`}
            onChange={(e) => setKey(e.target.value)}
          />
          <Button type="submit" size="sm" disabled={!key.trim() || !!busy}>
            {busy === "save" ? "Saving…" : "Save"}
          </Button>
          <Button type="button" variant="ghost" size="sm" onClick={() => void Api.OpenKeyPage(c.id)}>
            Get a key <ArrowSquareOut />
          </Button>
        </form>
      )}
      {said && (
        <p role="status" className={said.bad ? "conn-said bad" : "conn-said"}>
          {said.text}
        </p>
      )}
    </li>
  );
}

export default function Connections() {
  const [all, setAll] = useState<gui.Connection[]>([]);
  useEffect(() => {
    Api.Connections()
      .then((c) => setAll(c ?? []))
      .catch(() => {});
  }, []);
  return (
    <section className="conns">
      <header className="page-heading">
        <h1>Connections</h1>
        <p className="muted">
          Voices and media from other services, with your own keys. They stay in your settings folder on this
          computer.
        </p>
      </header>
      <ul>
        {all.map((c) => (
          <Row key={c.id} c={c} onSaved={(next) => setAll(next ?? [])} />
        ))}
      </ul>
    </section>
  );
}
