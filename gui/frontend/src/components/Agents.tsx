// The AI agents on this computer: which one is used, and with which models.
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Api, agent, errorText, type gui } from "../lib/api";

/** The agent used last, and what is known about all of them. */
export function useAgents(load = true) {
  const [engine, set] = useState(() => localStorage.getItem("agent-engine") ?? "claude");
  const [accounts, setAccounts] = useState<agent.Account[]>([]);
  const [looked, setLooked] = useState(false);
  useEffect(() => {
    if (!load) return;
    Api.AgentAccounts()
      .then((a) => setAccounts(a ?? []))
      .catch(() => {})
      .finally(() => setLooked(true));
  }, [load]);
  const setEngine = (id: string) => {
    set(id);
    localStorage.setItem("agent-engine", id);
  };
  const account = accounts.find((a) => a.engine === engine);
  return {
    engine,
    setEngine,
    accounts,
    setAccounts,
    looked,
    account,
    name: account?.name || agentName(engine),
  };
}

const names: Record<string, string> = {
  claude: "Claude",
  codex: "Codex",
  antigravity: "Antigravity",
  opencode: "OpenCode",
};
export const agentName = (id: string) => names[id] ?? id;

export function AgentSelect({
  engine,
  accounts,
  onEngine,
  label = "Which AI to use",
  title,
  disabled,
}: {
  engine: string;
  accounts: agent.Account[];
  onEngine: (id: string) => void;
  label?: string;
  title?: string;
  disabled?: boolean;
}) {
  // What is not on this computer would only be in the way, except for the two
  // most people start with.
  const known = accounts.length
    ? accounts.filter(
        (a) => a.installed || a.engine === engine || a.engine === "claude" || a.engine === "codex",
      )
    : ["claude", "codex", ...(["claude", "codex"].includes(engine) ? [] : [engine])].map((id) =>
        agent.Account.createFrom({ engine: id, name: agentName(id), plan: "" }),
      );
  return (
    <NativeSelect
      size="sm"
      value={engine}
      aria-label={label}
      title={title}
      disabled={disabled}
      onChange={(e) => onEngine(e.target.value)}
    >
      {known.map((a) => (
        <NativeSelectOption key={a.engine} value={a.engine}>
          {a.name}
          {a.plan ? ` ${a.plan[0].toUpperCase()}${a.plan.slice(1)}` : ""}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}

/** The agents in Preferences. */
export function AgentSettings() {
  const { accounts, setAccounts, looked } = useAgents();
  const [error, setError] = useState("");
  const here = accounts.filter((a) => a.installed);
  return (
    <section className="panel agents">
      <h2>AI agents</h2>
      <p className="muted">
        Mascut uses the agents on this computer with the sign-in they already have: Claude Code, Codex,
        Antigravity and OpenCode. They see your words and small pictures, never your files or folders.
      </p>
      {here.length === 0 && <p>{looked ? "None is installed yet." : "Looking which ones are here…"}</p>}
      <ul>
        {here.map((a) => (
          <li key={a.engine}>
            <div>
              <strong>{a.name}</strong>{" "}
              <span className="muted">{a.signedIn ? "Ready" : "Not signed in"}</span>
              {!a.signedIn && a.canSignIn && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() =>
                    void Api.SignInAgent(a.engine)
                      .then((l) => setAccounts(l ?? []))
                      .catch((e) => setError(errorText(e)))
                  }
                >
                  Sign in
                </Button>
              )}
            </div>
            {a.note && <small>{a.note}</small>}
            {a.models && a.signedIn && <Models engine={a.engine} />}
          </li>
        ))}
      </ul>
      {error && (
        <p role="alert" className="notice error">
          {error}
        </p>
      )}
    </section>
  );
}

function Models({ engine }: { engine: string }) {
  const [all, setAll] = useState<agent.ModelInfo[]>([]);
  const [choice, setChoice] = useState<gui.AgentChoice | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    Promise.all([Api.AgentModels(engine), Api.AgentChoice(engine)])
      .then(([list, c]) => {
        setAll(list ?? []);
        setChoice(c);
      })
      .catch((e) => setError(errorText(e)));
  }, [engine]);
  if (error) return <small>{error}</small>;
  if (!choice || !all.length) return null;
  const say = (id: string) => all.find((m) => m.id === id)?.name ?? id;
  const change = (part: "main" | "quick", id: string) => {
    const next = agent.Choice.createFrom({ main: choice.main, quick: choice.quick, [part]: id });
    Api.ChooseModels(engine, next)
      .then(() => Api.AgentChoice(engine))
      .then(setChoice)
      .catch((e) => setError(errorText(e)));
  };
  const pick = (part: "main" | "quick", label: string, now: string) => (
    <label htmlFor={`${engine}-${part}`}>
      {label}
      <NativeSelect
        id={`${engine}-${part}`}
        size="sm"
        value={choice[part] ?? ""}
        aria-label={`${agentName(engine)}: ${label}`}
        onChange={(e) => change(part, e.target.value)}
      >
        <NativeSelectOption value="">
          Mascut chooses{!choice[part] && now ? ` (${say(now)})` : ""}
        </NativeSelectOption>
        {all.map((m) => (
          <NativeSelectOption key={m.id} value={m.id}>
            {m.name}
            {m.free ? ", free" : ""}
            {m.pictures ? "" : ", cannot see pictures"}
          </NativeSelectOption>
        ))}
      </NativeSelect>
    </label>
  );
  return (
    <div className="agent-models">
      {pick("main", "For planning", choice.nowMain)}
      {pick("quick", "For quick checks", choice.nowQuick)}
    </div>
  );
}
