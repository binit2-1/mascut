/**
 * Whether a message asks for a whole new video. In an open project almost
 * everything is about that project: "make the video longer", "turn this
 * recording into the next part of the video".
 */
export function wantsNewVideo(text: string): boolean {
  if (/\b(this|the|my|our) (whole |entire |same )?video\b/i.test(text)) return false;
  if (/\b(extend|longer|continue|next part|another (part|scene)|new (part|scene)|add)\b/i.test(text))
    return false;
  return (
    /\b(create|make|turn|build|generate)\b.*\bvideo\b/i.test(text) &&
    (/\b(audio|recording|voice ?over|podcast)\b/i.test(text) ||
      /\bvideo\s+(on|about|of|explaining|for)\b/i.test(text) ||
      /\b(new|another|separate|different) video\b/i.test(text))
  );
}
