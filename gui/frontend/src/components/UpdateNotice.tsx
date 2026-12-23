// A small note on the start screen when a newer Mascut is out. It opens the
// download page; nothing is installed from here.
import { X } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { BrowserOpenURL } from "../../wailsjs/runtime/runtime";
import { Api, type update } from "../lib/api";

export default function UpdateNotice({ current }: { current: string }) {
  const [release, setRelease] = useState<update.Release | null>(null);
  useEffect(() => {
    Api.NewVersion(current)
      .then(setRelease)
      .catch(() => {}); // no internet is no reason to say anything
  }, [current]);
  if (!release) return null;
  return (
    <section className="update-notice" aria-label="New version">
      <strong>Mascut {release.version} is out</strong>
      <button
        type="button"
        className="update-skip"
        aria-label="Skip this version"
        title="Skip this version"
        onClick={() => {
          setRelease(null);
          Api.SkipVersion(release.version).catch(() => {});
        }}
      >
        <X size={14} />
      </button>
      {!!release.news?.length && (
        <ul>
          {release.news.map((n) => (
            <li key={n}>{n}</li>
          ))}
        </ul>
      )}
      <Button type="button" size="sm" onClick={() => BrowserOpenURL(release.url)}>
        See and download
      </Button>
    </section>
  );
}

/** The switch in Preferences. */
export function UpdateSwitch() {
  const [on, setOn] = useState<boolean | null>(null);
  useEffect(() => {
    Api.UpdateNotice()
      .then(setOn)
      .catch(() => {});
  }, []);
  if (on === null) return null;
  return (
    <section className="panel update-switch">
      <h2>Updates</h2>
      <label>
        <input
          type="checkbox"
          checked={on}
          onChange={(e) => {
            const next = e.target.checked;
            setOn(next);
            Api.SetUpdateNotice(next).catch(() => setOn(!next));
          }}
        />
        Tell me when a newer Mascut is out
      </label>
      <p className="muted">
        Asks GitHub once a day which version is the newest. Nothing about you or your videos is sent, and
        nothing is installed by itself.
      </p>
    </section>
  );
}
