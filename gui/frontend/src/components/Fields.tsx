// The controls of the settings panel. Each one saves once, when you are done
// with it, so typing does not flood plan.json.
import { Plus, Trash } from "@phosphor-icons/react";
import { useEffect, useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";

type Entry = Record<string, unknown>;
type List = {
  k: string;
  label: string;
  kind: "list";
  one: string; // what one entry is called
  name: (e: Entry) => string;
  fields: (e: Entry) => Field[];
  blank: (list: Entry[]) => Entry | null; // null: nothing can be added yet
};
export type Field =
  | {
      k: string;
      label: string;
      kind: "text" | "area" | "number" | "bool" | "asset" | "trim" | "lines" | "phrases";
    }
  | { k: string; label: string; kind: "select"; options: string[]; names?: Record<string, string> }
  | List;

/** [1,2,3,5] is shown and typed as "1-3, 5". */
export function showLines(lines: number[]): string {
  const out: string[] = [];
  for (let i = 0; i < lines.length; i++) {
    const from = lines[i];
    while (lines[i + 1] === lines[i] + 1) i++;
    out.push(lines[i] === from ? `${from}` : `${from}-${lines[i]}`);
  }
  return out.join(", ");
}

export function readLines(text: string): number[] {
  const out = new Set<number>();
  for (const m of text.matchAll(/(\d+)(?:\s*-\s*(\d+))?/g)) {
    const from = Number(m[1]);
    const to = Math.min(Number(m[2] ?? from), from + 200);
    for (let n = from; n <= to; n++) if (n > 0) out.add(n);
  }
  return [...out].sort((a, b) => a - b);
}

// Cards, boxes and arrows: one folded entry each, opened to change it.
function ListInput({
  f,
  value,
  assets,
  onSet,
}: {
  f: List;
  value: Entry[];
  assets: string[];
  onSet: (v: unknown) => void;
}) {
  const next = f.blank(value);
  return (
    <div className="insp-list">
      <span className="insp-list-title">{f.label}</span>
      {value.map((entry, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: entries have no id of their own
        <details key={i} name={`list-${f.k}`}>
          <summary>
            <span>{f.name(entry) || `${f.one} ${i + 1}`}</span>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              aria-label={`Remove ${f.one.toLowerCase()} ${i + 1}`}
              title="Remove"
              onClick={(e) => {
                e.preventDefault();
                onSet(value.filter((_, j) => j !== i));
              }}
            >
              <Trash />
            </Button>
          </summary>
          {f.fields(entry).map((field) => (
            <FieldInput
              key={field.k}
              f={field}
              value={entry[field.k]}
              assets={assets}
              onSet={(v) => {
                const changed = { ...entry };
                if (v === null) delete changed[field.k];
                else changed[field.k] = v;
                onSet(value.map((old, j) => (j === i ? changed : old)));
              }}
            />
          ))}
        </details>
      ))}
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={!next}
        onClick={() => next && onSet([...value, next])}
      >
        <Plus /> Add {f.one.toLowerCase()}
      </Button>
    </div>
  );
}

// Which part of a clip plays, in seconds. Empty: from its start.
function TrimInput({ value, onSet }: { value?: number[]; onSet: (v: unknown) => void }) {
  const save = (from: number, to: number) => {
    if (!from && !to) return value && onSet(null);
    const start = Math.max(0, from || 0);
    const end = to > start ? to : start + 5;
    if (start !== value?.[0] || end !== value?.[1]) onSet([start, end]);
  };
  return (
    <div className="insp-row">
      <span>Use from (s)</span>
      <span className="insp-trim">
        {(["Start of the part used", "End of the part used"] as const).map((label, i) => (
          <Input
            key={`${label}-${value?.[i]}`}
            type="number"
            min={0}
            step={0.1}
            aria-label={label}
            placeholder={i ? "end" : "start"}
            defaultValue={value?.[i] ?? ""}
            onKeyDown={(e) => {
              if (e.key === "Enter") e.currentTarget.blur();
            }}
            onBlur={(e) => {
              const v = e.currentTarget.valueAsNumber;
              save(i === 0 ? v : (value?.[0] ?? 0), i === 1 ? v : (value?.[1] ?? 0));
            }}
          />
        ))}
      </span>
    </div>
  );
}

export function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <Label className="insp-row">
      <span>{label}</span>
      {children}
    </Label>
  );
}

// FieldInput keeps a local draft and commits on blur / Enter (text) or on
// change (select, checkbox), so typing does not flood plan.json with saves.
export function FieldInput({
  f,
  value,
  assets,
  onSet,
}: {
  f: Field;
  value: unknown;
  assets: string[];
  onSet: (v: unknown) => void;
}) {
  const shown =
    value === undefined || value === null
      ? ""
      : f.kind === "lines"
        ? showLines(value as number[])
        : f.kind === "phrases"
          ? (value as string[]).join("\n")
          : String(value);
  const [draft, setDraft] = useState(shown);
  useEffect(() => setDraft(shown), [shown]);

  const commit = () => {
    if (draft === shown) return;
    if (f.kind === "number") {
      onSet(draft.trim() === "" ? null : Number(draft));
      return;
    }
    if (f.kind === "lines") {
      const lines = readLines(draft);
      onSet(lines.length ? lines : null);
      return setDraft(showLines(lines));
    }
    if (f.kind === "phrases") {
      const list = draft
        .split("\n")
        .map((x) => x.trim())
        .filter(Boolean);
      return onSet(list.length ? list : null);
    }
    onSet(draft === "" ? null : draft);
  };
  const keys = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && f.kind !== "area" && f.kind !== "phrases") (e.target as HTMLElement).blur();
    if (e.key === "Escape") setDraft(shown);
  };

  const id = useId();
  switch (f.kind) {
    case "list":
      return <ListInput f={f} value={(value as Entry[]) ?? []} assets={assets} onSet={onSet} />;
    case "trim":
      return <TrimInput value={value as number[] | undefined} onSet={onSet} />;
    case "bool":
      return (
        <Label className="insp-row insp-check" htmlFor={id}>
          <Checkbox
            id={id}
            checked={value === true}
            aria-label={f.label}
            onCheckedChange={(checked) => onSet(checked ? true : null)}
          />
          <span>{f.label}</span>
        </Label>
      );
    case "select":
      return (
        <Row label={f.label}>
          <NativeSelect value={shown} onChange={(e) => onSet(e.target.value === "" ? null : e.target.value)}>
            {!f.options.includes(shown) && (
              <NativeSelectOption value={shown}>{shown || "(default)"}</NativeSelectOption>
            )}
            {f.options.map((o) => (
              <NativeSelectOption key={o} value={o}>
                {f.names?.[o] ?? (o || "(default)")}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
      );
    case "asset":
      return (
        <Row label={f.label}>
          <NativeSelect value={shown} onChange={(e) => onSet(e.target.value === "" ? null : e.target.value)}>
            <NativeSelectOption value="">(none)</NativeSelectOption>
            {!assets.includes(shown) && shown && (
              <NativeSelectOption value={shown}>{shown} (missing)</NativeSelectOption>
            )}
            {assets.map((a) => (
              <NativeSelectOption key={a}>{a}</NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
      );
    case "area":
    case "phrases":
      return (
        <Row label={f.label}>
          <Textarea
            rows={f.kind === "phrases" ? 2 : 3}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={keys}
          />
        </Row>
      );
    default:
      return (
        <Row label={f.label}>
          <Input
            type={f.kind === "number" ? "number" : "text"}
            step="any"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={keys}
          />
        </Row>
      );
  }
}
