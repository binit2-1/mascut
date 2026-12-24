import { useRef, useState } from "react";
import { TextMorph } from "torph/react";

export default function CopyButton({ text }: { text: string }) {
  const [state, setState] = useState("Copy");
  const back = useRef<ReturnType<typeof setTimeout>>(undefined);
  const copy = async () => {
    clearTimeout(back.current);
    try {
      await navigator.clipboard.writeText(text);
      setState("Copied");
    } catch {
      setState("Select it");
    }
    back.current = setTimeout(() => setState("Copy"), 1800);
  };
  return (
    <button
      type="button"
      onClick={copy}
      aria-label="Copy this command"
      className="min-h-9 shrink-0 cursor-pointer rounded-lg bg-raised px-3 text-sm text-ink hover:brightness-125"
    >
      <TextMorph as="span">{state}</TextMorph>
      <span className="sr-only" aria-live="polite">
        {state === "Copy" ? "" : state}
      </span>
    </button>
  );
}
