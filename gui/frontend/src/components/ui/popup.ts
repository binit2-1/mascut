import { useState } from "react";

export const popupClass =
  "z-50 max-h-[min(420px,var(--available-height))] min-w-44 origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10 outline-none";
export const itemClass =
  "relative flex w-full cursor-default items-center gap-2 rounded-md px-2 py-1.5 text-[13px] outline-none select-none data-disabled:pointer-events-none data-disabled:opacity-50 data-highlighted:bg-accent data-highlighted:text-accent-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0";

/**
 * A native modal dialog lies above everything else on the page, so a popup
 * that is opened in one has to be put inside of it.
 */
export function useHost() {
  const [host, setHost] = useState<HTMLElement | null>(null);
  return { host: host ?? undefined, find: (el: Element | null) => setHost(el?.closest("dialog") ?? null) };
}
