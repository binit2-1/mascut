// Every key of the editor. Where CapCut and Premiere have a key for something,
// both work, so nobody has to learn new ones.
import { X } from "@phosphor-icons/react";
import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/button";

const mac = /mac/i.test(navigator.platform);
const Ctrl = mac ? "⌘" : "Ctrl";

// One entry can have several ways; each is a list of keys pressed together.
const GROUPS: [string, [string, string[][]][]][] = [
  [
    "Play",
    [
      ["Play or pause", [["Space"]]],
      ["Back, pause, play", [["J"], ["K"], ["L"]]],
      ["One frame", [["←"], ["→"]]],
      [
        "Five frames",
        [
          ["Shift", "←"],
          ["Shift", "→"],
        ],
      ],
      ["Previous or next cut", [["↑"], ["↓"]]],
      ["Start or end", [["Home"], ["End"]]],
      ["Full screen", [[Ctrl, "Shift", "F"], ["`"]]],
    ],
  ],
  [
    "Cut",
    [
      [
        "Split at the playhead",
        [
          [Ctrl, "B"],
          [Ctrl, "K"],
        ],
      ],
      ["Remove what is left of the playhead", [["Q"]]],
      ["Remove what is right of the playhead", [["W"]]],
      ["Blade", [["B"], ["C"]]],
      ["Select", [["A"], ["V"]]],
      ["Delete", [["Del"]]],
    ],
  ],
  [
    "Arrange",
    [
      [
        "Copy, cut, paste",
        [
          [Ctrl, "C"],
          [Ctrl, "X"],
          [Ctrl, "V"],
        ],
      ],
      ["Duplicate", [["Alt", "drag"]]],
      ["Select several", [["Shift", "click"]]],
      ["Select everything", [[Ctrl, "A"]]],
      [
        "Move by one frame",
        [
          ["Alt", "←"],
          ["Alt", "→"],
        ],
      ],
      [
        "Undo, redo",
        [
          [Ctrl, "Z"],
          [Ctrl, "Shift", "Z"],
        ],
      ],
    ],
  ],
  [
    "Timeline",
    [
      ["Snapping", [["N"], ["S"]]],
      ["No snapping while you drag", [["Shift"]]],
      [
        "Zoom",
        [
          [Ctrl, "+"],
          [Ctrl, "-"],
          [Ctrl, "wheel"],
        ],
      ],
      ["Show the whole video", [["\\"]]],
      ["Add a marker", [["M"]]],
      ["Add text", [["T"]]],
      ["This list", [["?"]]],
    ],
  ],
];

export default function ShortcutsDialog({ onClose }: { onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => dialog.current?.showModal(), []);
  return (
    <dialog ref={dialog} className="np-dialog keys" aria-labelledby="keys-title" onClose={onClose}>
      <header className="keys-head">
        <div>
          <h2 id="keys-title">Keyboard shortcuts</h2>
          <p className="muted">The keys you know from CapCut and Premiere work here too.</p>
        </div>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label="Close"
          onClick={() => dialog.current?.close()}
        >
          <X size={16} />
        </Button>
      </header>
      <div className="keys-groups">
        {GROUPS.map(([name, rows]) => (
          <section key={name}>
            <h3>{name}</h3>
            <dl>
              {rows.map(([what, ways]) => (
                <div key={what}>
                  <dt>{what}</dt>
                  <dd>
                    {ways.map((keys) => (
                      <span key={keys.join()}>
                        {keys.map((k) => (
                          <kbd key={k}>{k}</kbd>
                        ))}
                      </span>
                    ))}
                  </dd>
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>
    </dialog>
  );
}
