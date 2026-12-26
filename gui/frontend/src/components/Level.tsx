import { type ReactNode, useEffect, useState } from "react";

/**
 * A loudness from 0 to 100 %. It is saved when you let go, so one pull is one
 * step to undo.
 */
export function Level({
  label,
  icon,
  value,
  onSet,
}: {
  label: string;
  icon?: ReactNode;
  value: number; // 0 to 1
  onSet: (value: number) => void;
}) {
  const saved = Math.round(value * 100);
  const [now, setNow] = useState(saved);
  useEffect(() => setNow(saved), [saved]);
  const save = () => {
    if (now !== saved) onSet(now / 100);
  };
  return (
    <div className="level">
      {icon}
      <span>{label}</span>
      <input
        type="range"
        className="range"
        min={0}
        max={100}
        value={now}
        aria-label={`${label}, loudness in percent`}
        onChange={(e) => setNow(Number(e.target.value))}
        onPointerUp={(e) => {
          save();
          e.currentTarget.blur(); // the editor's keys work again
        }}
        onKeyUp={save}
        onBlur={save}
      />
      <output>{now}%</output>
    </div>
  );
}
