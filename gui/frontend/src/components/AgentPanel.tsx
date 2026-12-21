import { ArrowRight, Sparkle, Stop } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Api, errorText, type gui, type plan } from "../lib/api";
import type { Ref } from "../lib/editor";
import type { Playhead } from "../lib/playhead";

type Props = {
  dir: string;
  playhead: Playhead;
  selected: Ref[];
  revision: string;
  onSaved: (res: gui.EditResult) => void;
  onSeek: (time: number) => void;
};

export default function AgentPanel({ dir, playhead, selected, revision, onSaved, onSeek }: Props) {
  const [engine, setEngine] = useState("codex");
  const [attachFrame, setAttachFrame] = useState(false);
  const [request, setRequest] = useState("");
  const [busy, setBusy] = useState(false);
  const [applying, setApplying] = useState(false);
  const [error, setError] = useState("");
  const [proposal, setProposal] = useState<gui.AgentProposal | null>(null);
  const active = useRef(false);
  useEffect(
    () => () => {
      if (active.current) void Api.StopAgent();
    },
    [],
  );

  const run = async (prompt: string) => {
    if (!prompt.trim() || active.current) return;
    active.current = true;
    setBusy(true);
    setError("");
    setProposal(null);
    try {
      setProposal(
        await Api.ProposeEdits(dir, engine, prompt, playhead.time, selected as plan.Ref[], attachFrame),
      );
    } catch (err) {
      const message = errorText(err);
      setError(message.includes("context canceled") ? "Agent stopped." : message);
    } finally {
      active.current = false;
      setBusy(false);
    }
  };
  const apply = async () => {
    if (!proposal?.edits?.length || proposal.revision !== revision) return;
    setApplying(true);
    setError("");
    try {
      onSaved(await Api.ApplyAtRevision(dir, proposal.revision, proposal.edits));
      setProposal(null);
    } catch (err) {
      setError(errorText(err));
    } finally {
      setApplying(false);
    }
  };
  return (
    <section className="insp agent-panel" aria-label="Agent">
      <label>
        Agent
        <select value={engine} onChange={(e) => setEngine(e.target.value)} disabled={busy || applying}>
          <option value="codex">Codex</option>
          <option value="claude">Claude Code</option>
        </select>
      </label>
      <p className="muted">Requests send the project plan and selected items to your configured agent.</p>
      <label>
        Editing request
        <textarea
          rows={3}
          value={request}
          onChange={(e) => setRequest(e.target.value)}
          placeholder="Make the opening punchier…"
        />
      </label>
      <label className="agent-attach">
        <input
          type="checkbox"
          checked={attachFrame}
          onChange={(e) => setAttachFrame(e.target.checked)}
          disabled={busy}
        />
        Attach the current frame
      </label>
      <div className="agent-actions">
        {busy ? (
          <button type="button" className="btn" onClick={() => void Api.StopAgent()}>
            <Stop size={14} /> Stop
          </button>
        ) : (
          <button
            type="button"
            className="btn primary"
            disabled={!request.trim() || applying}
            onClick={() => void run(request)}
          >
            <Sparkle size={14} /> Propose edits
          </button>
        )}
        <button
          type="button"
          className="btn"
          disabled={busy || applying}
          onClick={() =>
            void run(
              "Build the first visual draft for this script and voiceover. Plan a strong opening, vary the shot types, and use the available project media where relevant.",
            )
          }
        >
          First draft
        </button>
      </div>
      {busy && (
        <p role="status" className="muted">
          Preparing a proposal…
        </p>
      )}
      {error && (
        <p role="status" className="preview-error">
          {error}
        </p>
      )}
      {proposal && (
        <>
          <p>{proposal.summary}</p>
          <ul className="proposal-edits">
            {(proposal.edits ?? []).map((edit, index) => {
              const at =
                edit.op === "mark" || edit.op === "split" || edit.op === "edge"
                  ? edit.t
                  : edit.op === "move" || edit.op === "insert"
                    ? edit.start
                    : undefined;
              const label = [edit.op, edit.ref?.beat, edit.ref?.kind, edit.field].filter(Boolean).join(" ");
              return (
                // biome-ignore lint/suspicious/noArrayIndexKey: approved proposals are ordered, immutable batches
                <li key={`${index}-${label}`}>
                  {at === undefined ? (
                    label
                  ) : (
                    <button type="button" className="link" onClick={() => onSeek(at)}>
                      {label} · {at.toFixed(2)}s
                    </button>
                  )}
                  <details>
                    <summary>Details</summary>
                    <pre>{JSON.stringify(edit, null, 2)}</pre>
                  </details>
                </li>
              );
            })}
          </ul>
          {proposal.revision !== revision && (
            <p className="muted">The project changed. Request a new proposal.</p>
          )}
          <button
            type="button"
            className="btn primary"
            disabled={applying || !proposal.edits?.length || proposal.revision !== revision}
            onClick={() => void apply()}
          >
            Apply {proposal.edits?.length ?? 0} edits <ArrowRight size={14} />
          </button>
        </>
      )}
    </section>
  );
}
