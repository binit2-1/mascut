import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Api, errorText, type transcript } from "../lib/api";
import type { Doc } from "../renderer";

export default function CaptionWords({ dir }: { dir: string }) {
  const [revision, setRevision] = useState("");
  const [words, setWords] = useState<transcript.Word[]>([]);
  const [status, setStatus] = useState("");
  const [busy, setBusy] = useState(false);
  const load = async () => {
    const current = await Api.LoadEditor(dir);
    setRevision(current.revision);
    const doc = current.doc ? (JSON.parse(current.doc) as Doc) : null;
    setWords((doc?.captions?.lines ?? []).flatMap((line) => line.words));
  };
  useEffect(() => {
    let active = true;
    void Api.LoadEditor(dir)
      .then((current) => {
        if (!active) return;
        setRevision(current.revision);
        const doc = current.doc ? (JSON.parse(current.doc) as Doc) : null;
        setWords((doc?.captions?.lines ?? []).flatMap((line) => line.words));
      })
      .catch((err) => {
        if (active) setStatus(errorText(err));
      });
    return () => {
      active = false;
    };
  }, [dir]);

  const update = (index: number, patch: Partial<transcript.Word>) => {
    setWords((current) => current.map((word, i) => (i === index ? { ...word, ...patch } : word)));
  };
  const save = async (reset: boolean) => {
    setBusy(true);
    setStatus("");
    try {
      const res = await Api.SaveCaptionWords(dir, revision, reset ? [] : words);
      setRevision(res.revision);
      if (reset) await load();
      setStatus(reset ? "Restored automatic captions." : "Caption edits saved.");
    } catch (err) {
      setStatus(errorText(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <details className="caption-words">
      <summary>Edit caption words and timing</summary>
      {words.length === 0 ? (
        <p className="muted">Sync a video with captions enabled to edit its words.</p>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void save(false);
          }}
        >
          <table>
            <thead>
              <tr>
                <th>Word</th>
                <th>Start (s)</th>
                <th>End (s)</th>
              </tr>
            </thead>
            <tbody>
              {words.map((word, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: edits preserve the order of word slots
                <tr key={i}>
                  <td>
                    <Input
                      aria-label={`Word ${i + 1}`}
                      required
                      value={word.text}
                      onChange={(e) => update(i, { text: e.target.value })}
                    />
                  </td>
                  <td>
                    <Input
                      aria-label={`Word ${i + 1} start`}
                      type="number"
                      required
                      min={0}
                      step="0.001"
                      value={Number.isFinite(word.start) ? word.start : ""}
                      onChange={(e) => update(i, { start: e.target.valueAsNumber })}
                    />
                  </td>
                  <td>
                    <Input
                      aria-label={`Word ${i + 1} end`}
                      type="number"
                      required
                      min={0}
                      step="0.001"
                      value={Number.isFinite(word.end) ? word.end : ""}
                      onChange={(e) => update(i, { end: e.target.valueAsNumber })}
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <div className="row">
            <Button size="sm" type="submit" disabled={busy}>
              Save caption edits
            </Button>
            <Button variant="outline" size="sm" type="button" disabled={busy} onClick={() => void save(true)}>
              Restore automatic captions
            </Button>
          </div>
        </form>
      )}
      {status && <p role="status">{status}</p>}
    </details>
  );
}
