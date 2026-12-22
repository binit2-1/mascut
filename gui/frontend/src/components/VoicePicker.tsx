// Who reads the script: the service, the language and the voice, with a sample
// to listen to and the price before anything is spent.
import { CircleNotch, Play, Stop } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, errorText, type voice } from "../lib/api";

export type VoiceChoice = { engine: string; voice: string; name?: string; language: string };

export const languages: Record<string, string> = { en: "English", hi: "Hindi" };

// useVoice is the voice used last, kept for the next video.
export function useVoice(): [VoiceChoice, (c: VoiceChoice) => void] {
  const [choice, setChoice] = useState<VoiceChoice>({ engine: "local", voice: "", language: "en" });
  useEffect(() => {
    Api.Settings()
      .then((s) => {
        if (s.voice?.engine) setChoice({ ...s.voice, language: s.voice.language || "en" });
      })
      .catch(() => {});
  }, []);
  return [
    choice,
    (c) => {
      setChoice(c);
      void Api.SetVoice(c as voice.Choice).catch(() => {});
    },
  ];
}

// About 1,200 characters are spoken in a minute.
const perMinute = 1.2;

function price(e: voice.Engine, thousands: number) {
  return `${e.currency}${Math.max(0.01, (e.price ?? 0) * thousands).toFixed(2)}`;
}

export default function VoicePicker({
  value,
  onChange,
  letters,
  robot = false,
  disabled = false,
}: {
  value: VoiceChoice;
  onChange: (c: VoiceChoice) => void;
  letters?: number; // length of the script, once there is one
  robot?: boolean; // also offer the robot voice, for timing
  disabled?: boolean;
}) {
  const [engines, setEngines] = useState<voice.Engine[]>([]);
  const [voices, setVoices] = useState<voice.Voice[]>([]);
  const [error, setError] = useState("");
  const [sample, setSample] = useState<"" | "loading" | "playing">("");
  const audio = useRef<HTMLAudioElement | null>(null);
  const { engine: engineId, language } = value;

  useEffect(() => {
    Api.VoiceEngines()
      .then((e) => setEngines(e ?? []))
      .catch((e) => setError(errorText(e)));
    return () => audio.current?.pause();
  }, []);

  const engine = engines.find((e) => e.id === engineId);
  const ready = !!engine && !engine.problem;
  useEffect(() => {
    setVoices([]);
    setError("");
    audio.current?.pause();
    setSample("");
    if (!ready) return;
    let current = true;
    Api.Voices(engineId, language)
      .then((v) => current && setVoices(v ?? []))
      .catch((e) => current && setError(errorText(e)));
    return () => {
      current = false;
    };
  }, [engineId, language, ready]);

  // A voice of another service or language does not carry over.
  // biome-ignore lint/correctness/useExhaustiveDependencies: only when the list changes
  useEffect(() => {
    if (voices.length && !voices.some((v) => v.id === value.voice))
      onChange({ ...value, voice: voices[0].id, name: voices[0].name });
  }, [voices]);

  const listen = async () => {
    if (sample) {
      audio.current?.pause();
      setSample("");
      return;
    }
    setError("");
    setSample("loading");
    try {
      const free = voices.find((v) => v.id === value.voice)?.sample;
      const a = new Audio(free || (await Api.VoiceSample(value as voice.Choice)));
      audio.current = a;
      a.onended = () => setSample("");
      await a.play();
      setSample("playing");
    } catch (e) {
      setSample("");
      setError(errorText(e));
    }
  };

  return (
    <div className="voice">
      <div className="voice-row">
        <NativeSelect
          size="sm"
          value={engineId}
          disabled={disabled}
          aria-label="Voice service"
          onChange={(e) => onChange({ engine: e.target.value, voice: "", language })}
        >
          {engines
            .filter((e) => robot || e.id !== "espeak")
            .map((e) => (
              <NativeSelectOption key={e.id} value={e.id}>
                {e.name}
                {e.envKey ? "" : " (free)"}
              </NativeSelectOption>
            ))}
        </NativeSelect>
        <LanguageSelect
          value={language}
          disabled={disabled}
          onChange={(l) => onChange({ engine: engineId, voice: "", language: l })}
        />
        <NativeSelect
          size="sm"
          className="voice-name"
          value={value.voice}
          disabled={disabled || voices.length === 0}
          aria-label="Voice"
          onChange={(e) =>
            onChange({
              ...value,
              voice: e.target.value,
              name: voices.find((v) => v.id === e.target.value)?.name,
            })
          }
        >
          {voices.length === 0 && <NativeSelectOption value={value.voice}>Voice</NativeSelectOption>}
          {voices.map((v) => (
            <NativeSelectOption key={v.id} value={v.id}>
              {v.name}
              {v.about ? `, ${v.about}` : ""}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Button
          type="button"
          variant="outline"
          size="icon-sm"
          disabled={disabled || !ready || !value.voice}
          aria-label={sample ? "Stop the sample" : "Listen to this voice"}
          title={sample ? "Stop" : "Listen to this voice"}
          onClick={() => void listen()}
        >
          {sample === "loading" ? (
            <CircleNotch className="spin" />
          ) : sample ? (
            <Stop weight="fill" />
          ) : (
            <Play weight="fill" />
          )}
        </Button>
      </div>
      {error ? (
        <small role="alert" className="voice-error">
          {error}
        </small>
      ) : engine?.problem && engine.envKey ? (
        <small>{engine.name} needs your own key. Add it in Preferences, under Connections.</small>
      ) : engine?.problem ? (
        <small className="voice-error">{engine.problem}</small>
      ) : engine?.price ? (
        <small>
          {letters
            ? `About ${price(engine, letters / 1000)} of your ${engine.name} credit for this script.`
            : `About ${price(engine, perMinute)} of your ${engine.name} credit for each minute of video.`}
          {voices.length > 0 &&
            !voices[0].sample &&
            ` Listening costs ${price(engine, 0.04)}, once for each voice.`}
        </small>
      ) : (
        <small>Free, and made on this computer.</small>
      )}
    </div>
  );
}

export function LanguageSelect({
  value,
  onChange,
  disabled,
}: {
  value: string;
  onChange: (l: string) => void;
  disabled?: boolean;
}) {
  return (
    <NativeSelect
      size="sm"
      value={value}
      disabled={disabled}
      aria-label="Language"
      onChange={(e) => onChange(e.target.value)}
    >
      {Object.entries(languages).map(([id, name]) => (
        <NativeSelectOption key={id} value={id}>
          {name}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}
