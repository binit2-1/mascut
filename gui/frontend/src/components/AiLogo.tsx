// The mark of an AI, found by the name of the agent or the model. The shapes
// are from Lobe Icons (MIT); the marks belong to their companies.

import { Robot } from "@phosphor-icons/react";
import antigravity from "../brand/ai/antigravity.svg";
import claude from "../brand/ai/claude.svg";
import codex from "../brand/ai/codex.svg";
import deepseek from "../brand/ai/deepseek.svg";
import gemini from "../brand/ai/gemini.svg";
import grok from "../brand/ai/grok.svg";
import kimi from "../brand/ai/kimi.svg";
import meta from "../brand/ai/meta.svg";
import minimax from "../brand/ai/minimax.svg";
import mistral from "../brand/ai/mistral.svg";
import nvidia from "../brand/ai/nvidia.svg";
import openai from "../brand/ai/openai.svg";
import opencode from "../brand/ai/opencode.svg";
import qwen from "../brand/ai/qwen.svg";
import zhipu from "../brand/ai/zhipu.svg";

// The first that fits. One-coloured marks take the colour of the text.
const marks: [RegExp, string, "mono"?][] = [
  [/claude|anthropic|opus|sonnet|haiku|fable/, claude],
  [/gemini|gemma|google/, gemini],
  [/antigravity/, antigravity],
  [/^codex$/, codex, "mono"],
  [/gpt|openai|codex|\bo[1345]\b/, openai, "mono"],
  [/deepseek/, deepseek],
  [/qwen|qwq/, qwen],
  [/mistral|devstral|codestral|magistral/, mistral],
  [/nemotron|nvidia/, nvidia],
  [/llama|\bmeta\b/, meta],
  [/grok|\bxai\b/, grok, "mono"],
  [/glm|zhipu|z-ai/, zhipu],
  [/kimi|moonshot/, kimi, "mono"],
  [/minimax/, minimax],
  [/opencode/, opencode, "mono"],
];

/** `of` is the agent or model; `or` is used when nobody knows that model. */
export function AiLogo({ of, or, size = 16 }: { of: string; or?: string; size?: number }) {
  const find = (id = "") => marks.find(([re]) => re.test(id.toLowerCase()));
  const mark = find(of) ?? find(or);
  if (!mark) return <Robot size={size} aria-hidden="true" />;
  const box = { width: size, height: size };
  if (mark[2])
    return (
      <span
        className="ai-logo-mono"
        aria-hidden="true"
        style={{ ...box, maskImage: `url("${mark[1]}")`, WebkitMaskImage: `url("${mark[1]}")` }}
      />
    );
  return <img className="ai-logo" src={mark[1]} alt="" draggable={false} style={box} />;
}
