import { ArrowClockwise, GitCommit } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Api, errorText, type gui } from "../lib/api";

type Props = { project: gui.ProjectInfo | null };

function Diff({ text }: { text: string }) {
  return (
    <pre className="diff">
      {text
        .trimEnd()
        .split("\n")
        .map((ln, i) => {
          const cls =
            ln.startsWith("+++") || ln.startsWith("---")
              ? "meta"
              : ln.startsWith("+")
                ? "add"
                : ln.startsWith("-")
                  ? "del"
                  : "";
          return (
            // biome-ignore lint/suspicious/noArrayIndexKey: static diff lines
            <div key={i} className={cls}>
              {ln}
            </div>
          );
        })}
    </pre>
  );
}

// Nothing is pre-selected: every lesson needs an explicit yes from the human.
export default function LessonsView({ project }: Props) {
  const [review, setReview] = useState<gui.LessonReview | null>(null);
  const [approve, setApprove] = useState<Set<string>>(new Set());
  const [promote, setPromote] = useState<Set<string>>(new Set());
  const [golden, setGolden] = useState(false);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

  const load = useCallback(async () => {
    if (!project) return;
    setApprove(new Set());
    setPromote(new Set());
    setGolden(false);
    try {
      setReview(await Api.Lessons(project.dir));
    } catch (e) {
      setReview(null);
      setMsg({ ok: false, text: errorText(e) });
    }
  }, [project]);

  useEffect(() => {
    load();
  }, [load]);

  const toggle = (set: Set<string>, key: string, update: (s: Set<string>) => void) => {
    const next = new Set(set);
    next.has(key) ? next.delete(key) : next.add(key);
    update(next);
  };

  const apply = async () => {
    if (!project) return;
    try {
      const text = await Api.ApplyDecision(project.dir, {
        approve: [...approve],
        promote: [...promote],
        saveGolden: golden,
      });
      setMsg({ ok: true, text });
      load();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  };

  if (!project) return <p className="notice">Open a project first.</p>;
  const nothing = approve.size === 0 && promote.size === 0 && !golden;

  return (
    <>
      <header className="row" style={{ justifyContent: "space-between" }}>
        <div>
          <h1>Lessons</h1>
          <p className="muted">
            What the agent can learn from your edits to its draft. Only what you tick is written, then
            committed to git.
          </p>
        </div>
        <button type="button" className="btn" onClick={load}>
          <ArrowClockwise size={16} /> Refresh
        </button>
      </header>
      {msg && <p className={`notice ${msg.ok ? "ok" : "error"}`}>{msg.text}</p>}
      {review?.alreadyLearned && <p className="notice">Already learned from this draft and final plan.</p>}
      {review && (
        <>
          <h2>Your changes ({review.changes?.length ?? 0})</h2>
          {review.changes?.length ? (
            <pre className="diff">{review.changes.join("\n")}</pre>
          ) : (
            <p className="muted">No differences between plan.draft.json and plan.json.</p>
          )}
          <h2>Proposed lessons</h2>
          {review.lessons?.length ? (
            review.lessons.map((l) => (
              <label key={l.key} className="card lesson">
                <input
                  type="checkbox"
                  checked={approve.has(l.key)}
                  onChange={() => toggle(approve, l.key, setApprove)}
                />
                <div>
                  <strong>{l.text}</strong>
                  {l.evidence.map((e) => (
                    <div key={e} className="muted">
                      because {e}
                    </div>
                  ))}
                  <Diff text={l.diff} />
                </div>
              </label>
            ))
          ) : (
            <p className="muted">No lessons to propose.</p>
          )}
          {review.promotable?.length > 0 && (
            <>
              <h2>Promote into SKILL.md</h2>
              {review.promotable.map((e) => (
                <label key={e.Key} className="card lesson">
                  <input
                    type="checkbox"
                    checked={promote.has(e.Key)}
                    onChange={() => toggle(promote, e.Key, setPromote)}
                  />
                  <div>
                    <strong>{e.Text}</strong>
                    <div className="muted">approved {e.Seen} times</div>
                  </div>
                </label>
              ))}
            </>
          )}
          <label className="row" style={{ marginTop: 16 }}>
            <input type="checkbox" checked={golden} onChange={() => setGolden(!golden)} />
            Save the final plan as a golden example (regression test for future skill changes)
          </label>
          <div className="row" style={{ marginTop: 16 }}>
            <button type="button" className="btn primary" disabled={nothing} onClick={apply}>
              <GitCommit size={16} /> Apply and commit
            </button>
          </div>
          <h2>In lessons.md ({review.current?.length ?? 0})</h2>
          {review.current?.map((e) => (
            <p key={e.Key}>
              {e.Text} <span className="badge">×{e.Seen}</span>
            </p>
          ))}
        </>
      )}
    </>
  );
}
