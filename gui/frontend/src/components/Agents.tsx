// The AI agents on this computer: which one is used, and with which models.
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Select, SelectGroup, SelectItem } from "@/components/ui/select";
import { Api, agent, errorText, type gui } from "../lib/api";
import { AiLogo } from "./AiLogo";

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

// Asking for the models takes a moment, so every list is asked for once.
const lists = new Map<string, Promise<agent.ModelInfo[]>>();
function modelsOf(engine: string): Promise<agent.ModelInfo[]> {
  let list = lists.get(engine);
  if (!list) {
    list = Api.AgentModels(engine).then((l) => l ?? []);
    list.catch(() => lists.delete(engine));
    lists.set(engine, list);
  }
  return list;
}

/** Which AI does it, and with which of its models. */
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
  const [models, setModels] = useState<Record<string, agent.ModelInfo[]>>({});
  const [chosen, setChosen] = useState<Record<string, gui.AgentChoice>>({});
  const read = (id: string) => {
    void Api.AgentChoice(id)
      .then((c) => c && setChosen((all) => ({ ...all, [id]: c })))
      .catch(() => {});
    void modelsOf(id)
      .then((l) => setModels((all) => ({ ...all, [id]: l })))
      .catch(() => {}); // it still works with its own choice
  };
  // biome-ignore lint/correctness/useExhaustiveDependencies: read only sets state
  useEffect(() => {
    if (accounts.find((a) => a.engine === engine)?.signedIn) read(engine);
  }, [engine, accounts]);
  const pick = (value: string) => {
    const [id, model = ""] = value.split("\t");
    if (id !== engine) onEngine(id);
    const before = chosen[id];
    if (!before || (before.main ?? "") === model) return;
    void Api.ChooseModels(id, agent.Choice.createFrom({ main: model, quick: before.quick }))
      .then(() => read(id))
      .catch(() => read(id));
  };
  const main = chosen[engine]?.main ?? "";
  const nameOf = (id: string, model: string) => models[id]?.find((m) => m.id === model)?.name ?? model;
  const account = known.find((a) => a.engine === engine);
  return (
    <Select
      value={`${engine}\t${main}`}
      onValue={pick}
      onOpen={() => {
        for (const a of known) if (a.signedIn && a.models) read(a.engine);
      }}
      label={label}
      title={title}
      disabled={disabled}
      className="agent-select"
      shown={
        <>
          <AiLogo of={main || engine} or={engine} />
          <span className="truncate">
            {main ? nameOf(engine, main) : (account?.name ?? agentName(engine))}
          </span>
        </>
      }
    >
      {known.map((a) => {
        const list = a.signedIn ? (models[a.engine] ?? []) : [];
        const own = chosen[a.engine]?.nowMain;
        const plan = a.plan ? `${a.plan[0].toUpperCase()}${a.plan.slice(1)}` : "";
        return (
          <SelectGroup key={a.engine} label={[a.name, plan].filter(Boolean).join(" ")}>
            <SelectItem
              value={`${a.engine}\t`}
              note={
                a.signedIn === false && accounts.length
                  ? a.installed
                    ? "Not signed in"
                    : "Not installed"
                  : !chosen[a.engine]?.main && own
                    ? nameOf(a.engine, own)
                    : undefined
              }
            >
              <AiLogo of={a.engine} /> {list.length ? "Its usual model" : a.name}
            </SelectItem>
            {list.map((m) => (
              <SelectItem
                key={m.id}
                value={`${a.engine}\t${m.id}`}
                note={[m.free && "Free", !m.pictures && "Cannot see pictures"].filter(Boolean).join(", ")}
              >
                <AiLogo of={`${m.id} ${m.name}`} or={a.engine} /> {m.name}
              </SelectItem>
            ))}
          </SelectGroup>
        );
      })}
    </Select>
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
              <AiLogo of={a.engine} size={18} /> <strong>{a.name}</strong>{" "}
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
    Promise.all([modelsOf(engine), Api.AgentChoice(engine)])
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
    <div className="agent-model">
      <span>{label}</span>
      <Select
        value={choice[part] ?? ""}
        label={`${agentName(engine)}: ${label}`}
        onValue={(id) => change(part, id)}
        shown={
          <>
            <AiLogo of={choice[part] || now || engine} or={engine} />
            <span className="truncate">
              {choice[part] ? say(choice[part] ?? "") : `Mascut chooses${now ? ` (${say(now)})` : ""}`}
            </span>
          </>
        }
      >
        <SelectItem value="" note={!choice[part] && now ? say(now) : undefined}>
          <AiLogo of={engine} /> Mascut chooses
        </SelectItem>
        {all.map((m) => (
          <SelectItem
            key={m.id}
            value={m.id}
            note={[m.free && "Free", !m.pictures && "Cannot see pictures"].filter(Boolean).join(", ")}
          >
            <AiLogo of={`${m.id} ${m.name}`} or={engine} /> {m.name}
          </SelectItem>
        ))}
      </Select>
    </div>
  );
  return (
    <div className="agent-models">
      {pick("main", "For planning", choice.nowMain)}
      {pick("quick", "For quick checks", choice.nowQuick)}
    </div>
  );
}
