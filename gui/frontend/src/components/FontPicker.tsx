import { Plus } from "@phosphor-icons/react";
import { useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOptGroup, NativeSelectOption } from "@/components/ui/native-select";
import { errorText } from "../lib/api";
import type { FontLibrary } from "../lib/editor";

const bundled = [
  ["geist", "Geist"],
  ["geist-mono", "Geist Mono"],
  ["condensed", "Anton"],
  ["comic", "Bangers"],
  ["comic2", "Luckiest Guy"],
  ["chunky", "Mascut Chunky"],
  ["pixel", "Press Start 2P"],
];

type Props = {
  value: string;
  fonts?: FontLibrary;
  onChange: (id: string) => Promise<void>;
  onImport: () => Promise<void>;
};

export default function FontPicker({ value, fonts, onChange, onImport }: Props) {
  const id = useId();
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
        <Label htmlFor={id}>
          <NativeSelect
            id={id}
            aria-label="Font"
            value={value}
            disabled={loading}
            onChange={(e) => {
              const id = e.target.value;
              void run(() => onChange(id));
            }}
          >
            <NativeSelectOption value="">Default font</NativeSelectOption>
            {!known && <NativeSelectOption value={value}>{value} (missing)</NativeSelectOption>}
            <NativeSelectOptGroup label="Bundled fonts">
              {bundled.map(([id, family]) => (
                <NativeSelectOption key={id} value={id}>
                  {family}
                </NativeSelectOption>
              ))}
            </NativeSelectOptGroup>
            {imported.length > 0 && (
              <NativeSelectOptGroup label="Project fonts">
                {imported.map(([id, font]) => (
                  <NativeSelectOption key={id} value={id}>
                    {font.family}
                  </NativeSelectOption>
                ))}
              </NativeSelectOptGroup>
            )}
          </NativeSelect>
        </Label>
        <Button
          type="button"
          variant="outline"
          size="icon-sm"
          title="Add a font from your computer"
          aria-label="Add a font"
          disabled={loading}
          onClick={() => void run(onImport)}
        >
          <Plus size={14} />
        </Button>
      </div>
      {error && (
        <p className="muted" role="status">
          {error}
        </p>
      )}
    </div>
  );
}
