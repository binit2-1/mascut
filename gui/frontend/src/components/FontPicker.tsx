import { Plus } from "@phosphor-icons/react";
import { useState } from "react";
import { errorText } from "../lib/api";
import type { FontLibrary } from "../lib/editor";

const bundled = [
  ["geist", "Geist"],
  ["geist-mono", "Geist Mono"],
  ["condensed", "Anton"],
  ["comic", "Bangers"],
  ["comic2", "Luckiest Guy"],
  ["pixel", "Press Start 2P"],
];

type Props = {
  value: string;
  fonts?: FontLibrary;
  onChange: (id: string) => Promise<void>;
  onImport: () => Promise<void>;
};

export default function FontPicker({ value, fonts, onChange, onImport }: Props) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const run = async (change: () => Promise<void>) => {
    setLoading(true);
    setError("");
    try {
      await change();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setLoading(false);
    }
  };
  const imported = Object.entries(fonts ?? {}).sort(([, a], [, b]) => a.family.localeCompare(b.family));
  const known = value === "" || bundled.some(([id]) => id === value) || Boolean(fonts?.[value]);
  return (
    <div className="font-picker">
      <div className="font-picker-controls">
        <label>
          <span>Font family</span>
          <select
            value={value}
            disabled={loading}
            onChange={(e) => {
              const id = e.target.value;
              void run(() => onChange(id));
            }}
          >
            <option value="">Default font</option>
            {!known && <option value={value}>{value} (missing)</option>}
            <optgroup label="Bundled fonts">
              {bundled.map(([id, family]) => (
                <option key={id} value={id}>
                  {family}
                </option>
              ))}
            </optgroup>
            {imported.length > 0 && (
              <optgroup label="Project fonts">
                {imported.map(([id, font]) => (
                  <option key={id} value={id}>
                    {font.family}
                  </option>
                ))}
              </optgroup>
            )}
          </select>
        </label>
        <button type="button" className="btn" disabled={loading} onClick={() => void run(onImport)}>
          <Plus size={14} /> Add font
        </button>
      </div>
      {error && (
        <p className="muted" role="status">
          {error}
        </p>
      )}
    </div>
  );
}
