// What the AI is thinking and doing, as a line of steps that folds away when
// it is done. Shaped after prompt-kit's Chain of Thought and Text Shimmer
// (prompt-kit.com, MIT), with Mascut's icons and colours.
import { Collapsible } from "@base-ui/react/collapsible";
import { Brain, CaretDown, CheckCircle, Circle, GlobeSimple, TerminalWindow } from "@phosphor-icons/react";
import { useEffect, useState } from "react";

export type Step = { kind: "step" | "thinking" | "search" | "tool"; text: string };

const icons = { step: CheckCircle, thinking: Brain, search: GlobeSimple, tool: TerminalWindow };

/** Adds a live event. Thinking arrives in pieces; a blank line ends a thought. */
export function addStep(steps: Step[], e: { kind: string; text: string }): Step[] {
  if (e.kind === "step" || e.kind === "search" || e.kind === "tool")
    return [...steps, { kind: e.kind, text: e.text }];
  if (e.kind !== "thinking") return steps;
  const last = steps.at(-1);
  const open = last?.kind === "thinking" && !last.text.endsWith("\n\n");
  const text = (open ? last.text : "") + e.text;
  const parts = text.split(/(?<=\n\n)/).map((t): Step => ({ kind: "thinking", text: t }));
  return [...(open ? steps.slice(0, -1) : steps), ...parts];
}

export function ChainOfThought({
  steps,
  running,
  startedAt,
  seconds,
}: {
  steps: Step[];
  running: boolean;
  startedAt: number;
  seconds?: number;
}) {
  // Open while it works, folded once it has answered, unless you choose.
  const [choice, setChoice] = useState<boolean | null>(null);
  const [now, setNow] = useState(startedAt);
  useEffect(() => {
    if (!running) return;
    const id = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(id);
  }, [running]);
  const elapsed = seconds ?? Math.max(0, Math.round((now - startedAt) / 1000));
  return (
    <Collapsible.Root className="cot" open={choice ?? running} onOpenChange={setChoice}>
      <Collapsible.Trigger className="cot-head" data-running={running || undefined}>
        <span role={running ? "status" : undefined}>
          {running ? "Thinking" : `Thought for ${elapsed < 2 ? "a moment" : `${elapsed}s`}`}
        </span>
        {running && elapsed > 3 && <time>{elapsed}s</time>}
        <CaretDown size={13} />
      </Collapsible.Trigger>
      <Collapsible.Panel className="cot-panel">
        <ol>
          {steps.map((s, i) => {
            const Icon = icons[s.kind];
            return (
              // biome-ignore lint/suspicious/noArrayIndexKey: steps are only ever added at the end
              <li key={i} data-kind={s.kind}>
                <Icon size={15} />
                <p>{s.kind === "search" ? `Searched the web for “${s.text}”` : s.text.trim()}</p>
              </li>
            );
          })}
          {running && (
            <li className="cot-next">
              <Circle size={8} weight="fill" />
              <p>Working…</p>
            </li>
          )}
        </ol>
      </Collapsible.Panel>
    </Collapsible.Root>
  );
}
