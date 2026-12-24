import { useEffect, useState } from "react";
import { TextMorph } from "torph/react";

const WAYS = ["an idea.", "a script.", "your voice."];

/** The end of the headline: it goes through the three ways to start, twice,
 * and rests on the first. */
export default function HeroWord() {
  const [step, setStep] = useState(0);
  useEffect(() => {
    if (step >= WAYS.length * 2 || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const t = setTimeout(() => setStep(step + 1), 2200);
    return () => clearTimeout(t);
  }, [step]);
  return <TextMorph as="span">{WAYS[step % WAYS.length]}</TextMorph>;
}
