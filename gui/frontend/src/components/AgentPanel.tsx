// The AI chat. Messages, typing box and scrolling come from assistant-ui
// (assistant-ui.com); Mascut keeps the messages and runs the local agent.
import {
  AssistantRuntimeProvider,
  ComposerPrimitive,
  MessagePrimitive,
  ThreadPrimitive,
  useAuiState,
  useExternalStoreRuntime,
} from "@assistant-ui/react";
import {
  ArrowDown,
  ArrowUp,
  Check,
  FileAudio,
  FilmSlate,
  FilmStrip,
  FrameCorners,
  Image as ImageIcon,
  NotePencil,
  Paperclip,
  Plus,
  ShieldWarning,
  Sparkle,
  Stop,
  Warning,
  Waveform,
  X,
} from "@phosphor-icons/react";
import { createContext, useContext, useEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { gui } from "../../wailsjs/go/models";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { Api, errorText } from "../lib/api";
import { type Creation, startPart } from "../lib/creation";
import { describeEdit, describeSelection } from "../lib/describe";
import { fileName } from "../lib/drop";
import type { PPlan, Ref } from "../lib/editor";
import { wantsNewVideo } from "../lib/newVideo";
import type { Playhead } from "../lib/playhead";
import { AgentSelect, useAgents } from "./Agents";
import { AllowCard, FullAccessDialog, useFullAccess, type Wish } from "./Allow";
import { addStep, ChainOfThought, type Step } from "./ChainOfThought";
import { lengthName } from "./PartDialog";

type Props = {
  dir: string;
  plan: PPlan | null;
  playhead: Playhead;
  selected: Ref[];
  onClearSelection: () => void;
  revision: string;
  onSaved: (res: gui.EditResult) => void;
  onSeek: (time: number) => void;
  onCreateVideo: (idea?: string, recording?: string) => void;
  onAddPart: () => void;
  /** Audio attached to the next message. */
  files: string[];
  onFiles: (files: string[]) => void;
  /** Names of their pictures and clips attached to it. */
  own: string[];
  onOwn: (names: string[]) => void;
  onAttach: (path: string) => void;
};

type Message = {
  id: string;
  role: "user" | "assistant";
  text: string;
  failed?: boolean;
  running?: boolean;
  steps?: Step[];
  startedAt?: number;
  seconds?: number;
  proposal?: gui.AgentProposal;
  changes?: { text: string; at?: number }[];
  applied?: boolean;
  files?: string[];
};

const ideas = [
  { title: "Suggest scenes to add", icon: Sparkle },
  { title: "Make the opening punchier", icon: Sparkle },
  { title: "Add stickers where the video feels empty", icon: Sparkle },
];
// A whole draft is made by the video maker, which plans, checks and looks at
// all of it. It becomes a new project, so nothing here is lost.
const wantsDraft = /\b(first|whole|complete|full) draft\b/i;

// Each project keeps its chat while the app is open.
const chats = new Map<string, Message[]>();
const remembered = new Set<number>(); // creations that are in their chat already

/** Keeps how a video was made as the first messages of its chat. */
export function rememberCreation(c: Creation) {
  if (!c.dir || remembered.has(c.startedAt)) return;
  remembered.add(c.startedAt);
  const before = chats.get(c.dir) ?? [];
  chats.set(c.dir, [
    ...before,
    { id: crypto.randomUUID(), role: "user", text: c.request },
    {
      id: crypto.randomUUID(),
      role: "assistant",
      text:
        c.error ||
        (c.extends
          ? "The new part is in the video. Play it, then tell me what to change or what comes next."
          : "The first draft is ready. Play it, then tell me what to change or what comes next."),
      failed: !!c.error && c.error !== "Stopped.",
      steps: c.steps,
      startedAt: c.startedAt,
      seconds: c.seconds,
    },
  ]);
}

type Chat = {
  messages: Message[];
  revision: string;
  applying: boolean;
  apply: (m: Message) => void;
  addPart: (part: gui.NewPart) => void;
  seconds: number;
  onSeek: (time: number) => void;
};
const ChatContext = createContext<Chat | null>(null);
const useChat = () => {
  const chat = useContext(ChatContext);
  if (!chat) throw new Error("chat is missing");
  return chat;
};

function UserMessage() {
  const id = useAuiState((s) => s.message.id);
  const files = useChat().messages.find((m) => m.id === id)?.files ?? [];
  return (
    <MessagePrimitive.Root className="chat-user">
      {files.map((f) => (
        <span key={f} className="chat-file">
          <FileAudio size={14} /> {fileName(f)}
        </span>
      ))}
      <MessagePrimitive.Parts />
    </MessagePrimitive.Root>
  );
}

// The reply comes as JSON with the message first, so its words can be shown
// while the rest is still being written.
function partialReply(raw: string): string {
  if (!raw.trimStart().startsWith("{") && !raw.includes("```")) return raw;
  const m = /"summary"\s*:\s*"((?:[^"\\]|\\.)*)/.exec(raw);
  if (!m) return "";
  try {
    return JSON.parse(`"${m[1]}"`);
  } catch {
    return "";
  }
}

// How it was and how it would be. Press a picture to go there.
function Looks({ looks, onSeek }: { looks: gui.Look[]; onSeek: (time: number) => void }) {
  return (
    <div className="chat-looks">
      <span>Before</span>
      <span>After</span>
      {looks.map((l) => (
        <button
          key={l.at}
          type="button"
          title={`Go to ${l.at.toFixed(1)} s`}
          aria-label={`Before and after at ${l.at.toFixed(1)} seconds`}
          onClick={() => onSeek(l.at)}
        >
          <img src={l.before} alt="" draggable={false} />
          <img src={l.after} alt="" draggable={false} />
        </button>
      ))}
    </div>
  );
}

function AssistantMessage() {
  const id = useAuiState((s) => s.message.id);
  const { messages, revision, applying, apply, addPart, seconds, onSeek } = useChat();
  const m = messages.find((x) => x.id === id);
  if (!m) return null;
  const stale = !!m.proposal && !m.applied && m.proposal.revision !== revision;
  return (
    <MessagePrimitive.Root className="chat-ai" data-failed={m.failed || undefined}>
      {m.steps && (
        <ChainOfThought
          steps={m.steps}
          running={!!m.running}
          startedAt={m.startedAt ?? 0}
          seconds={m.seconds}
        />
      )}
      {m.failed && <Warning size={16} weight="fill" />}
      {m.text && <MessagePrimitive.Parts />}
      {!!m.proposal?.extend?.length && (
        <div className="chat-changes">
          <ul className="chat-parts">
            {m.proposal.extend.map((n, i) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: a suggestion never changes
              <li key={i}>
                <strong>{n.title || "New part"}</strong>
                <span>{n.request}</span>
                <small>
                  {n.audio ? "Your recording" : lengthName(n.seconds || 30)},{" "}
                  {n.after === "start" ? "at the beginning" : n.after ? "in the middle" : "at the end"}
                  {n.cost && `. Reading it aloud costs ${n.cost}`}
                </small>
                <Button type="button" size="sm" disabled={!seconds} onClick={() => addPart(n)}>
                  Add this part
                </Button>
              </li>
            ))}
          </ul>
        </div>
      )}
      {!!m.changes?.length && (
        <div className="chat-changes">
          {!!m.proposal?.looks?.length && <Looks looks={m.proposal.looks} onSeek={onSeek} />}
          <ul>
            {m.changes.map((c, i) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: a suggestion never changes
              <li key={i}>
                <button type="button" disabled={c.at === undefined} onClick={() => onSeek(c.at ?? 0)}>
                  <span>{c.text}</span>
                  {c.at !== undefined && <time>{c.at.toFixed(1)}s</time>}
                </button>
              </li>
            ))}
          </ul>
          {m.proposal?.cost && !m.applied && (
            <p className="chat-applied">Reading it aloud costs {m.proposal.cost}.</p>
          )}
          {m.applied ? (
            <p className="chat-applied">
              <Check size={14} weight="bold" /> Added to the video. Undo takes it back.
            </p>
          ) : stale ? (
            <p className="chat-applied">The video changed since. Ask again to get a fresh suggestion.</p>
          ) : (
            <Button type="button" size="sm" disabled={applying} onClick={() => apply(m)}>
              {applying && m.proposal?.voice
                ? "Listening to it…"
                : applying && m.proposal?.say?.length
                  ? "Reading it aloud…"
                  : m.changes.length === 1
                    ? "Apply change"
                    : `Apply ${m.changes.length} changes`}
            </Button>
          )}
        </div>
      )}
    </MessagePrimitive.Root>
  );
}

export default function AgentPanel({
  dir,
  plan: p,
  playhead,
  selected,
  onClearSelection,
  revision,
  onSaved,
  onSeek,
  onCreateVideo,
  onAddPart,
  files,
  onFiles,
  own,
  onOwn,
  onAttach,
}: Props) {
  const { engine, setEngine, accounts, setAccounts, account, name: engineName } = useAgents();
  const [fullOn, setFull] = useFullAccess(engine);
  const full = fullOn && !!account?.full;
  const [askFull, setAskFull] = useState(false);
  const [wish, setWish] = useState<Wish | null>(null);
  const [attachFrame, setAttachFrame] = useState(false);
  const [messages, setMessages] = useState<Message[]>(() => chats.get(dir) ?? []);
  const [busy, setBusy] = useState(false);
  const [applying, setApplying] = useState(false);
  const active = useRef(false);
  const [signingIn, setSigningIn] = useState(false);
  const [signInError, setSignInError] = useState("");
  const about = selected.filter((r) => r.kind !== "marker");
  const signIn = async () => {
    setSigningIn(true);
    setSignInError("");
    try {
      setAccounts((await Api.SignInAgent(engine)) ?? []);
    } catch (err) {
      setSignInError(errorText(err));
    } finally {
      setSigningIn(false);
    }
  };
  useEffect(() => {
    chats.set(dir, messages);
  }, [dir, messages]);
  useEffect(
    () => () => {
      if (active.current) void Api.StopAgent();
    },
    [],
  );

  const patch = (id: string, change: (m: Message) => Partial<Message>) =>
    setMessages((list) => list.map((m) => (m.id === id ? { ...m, ...change(m) } : m)));

  const ask = async (text: string) => {
    if (!text.trim() || active.current) return;
    // "Here is an audio, create a video out of this", "create a video on Go in
    // 30 sec": a new video is a job of its own, always in the house style.
    const recording = /\b(audio|recording|voice ?over|podcast)\b/i.test(text);
    if (wantsNewVideo(text)) {
      setMessages((list) => [
        ...list,
        { id: crypto.randomUUID(), role: "user", text },
        {
          id: crypto.randomUUID(),
          role: "assistant",
          text: recording
            ? files.length
              ? "I'll make the whole first draft from it, as a new project. Check the shape, then press Create video."
              : "Choose the recording and I'll make the whole first draft as a new project."
            : "I'll make that as a new project. Check the length and shape, then press Create video.",
        },
      ]);
      onCreateVideo(recording ? "" : text, recording ? files[0] : "");
      if (recording) onFiles([]);
      return;
    }
    const spoken = p?.audio?.narration;
    if (wantsDraft.test(text) && spoken) {
      setMessages((list) => [
        ...list,
        { id: crypto.randomUUID(), role: "user", text },
        {
          id: crypto.randomUUID(),
          role: "assistant",
          text: "I'll make the whole draft from this voice, as a new project. This one stays as it is. Check the shape, then press Create video.",
        },
      ]);
      onCreateVideo("", /^([/\\]|[a-z]:)/i.test(spoken) ? spoken : `${dir}/${spoken}`);
      return;
    }
    active.current = true;
    const history = messages.filter((m) => !m.failed).map(({ role, text }) => ({ role, text }));
    const id = crypto.randomUUID();
    const startedAt = Date.now();
    setMessages((list) => [
      ...list,
      { id: crypto.randomUUID(), role: "user", text, files: [...new Set([...own, ...files.map(fileName)])] },
      { id, role: "assistant", text: "", running: true, steps: [], startedAt },
    ]);
    setBusy(true);
    let raw = "";
    const off = EventsOn("agent:event", (e: { kind: string; text: string }) => {
      if (e.kind === "text") {
        raw += e.text;
        const reply = partialReply(raw);
        patch(id, () => ({ text: reply }));
      } else if (e.kind === "allow") setWish(JSON.parse(e.text));
      else if (e.kind === "answered") setWish(null);
      else {
        if (e.kind === "step" || e.kind === "tool") raw = ""; // what comes next is a new answer
        patch(id, (m) => ({ steps: addStep(m.steps ?? [], e) }));
      }
    });
    const finish = (m: Partial<Message>) =>
      patch(id, () => ({ ...m, running: false, seconds: Math.round((Date.now() - startedAt) / 1000) }));
    try {
      const proposal = await Api.ProposeEdits(
        dir,
        gui.AgentRequest.createFrom({
          engine,
          text,
          at: playhead.time,
          selected: about,
          only: about.length > 0,
          frame: attachFrame,
          history,
          full,
          files,
          own,
        }),
      );
      const edits = proposal.edits ?? [];
      const say = proposal.say ?? [];
      const voice = proposal.voice;
      const extend = proposal.extend ?? [];
      const useful = edits.length > 0 || say.length > 0 || !!voice || extend.length > 0;
      // A question back is about the same files, so they stay attached.
      if (useful) {
        onFiles([]);
        onOwn([]);
      }
      finish({
        text: proposal.summary || (useful ? "Here is what I would change." : "Nothing to change."),
        proposal: useful ? proposal : undefined,
        changes: [
          ...(voice
            ? [
                {
                  text: `Use ${fileName(proposal.voiceOf ?? "")} as the voice${voice.line ? " of this sentence" : ""}`,
                  at: p?.beats.find((b) => b.id === voice.line)?.start,
                },
              ]
            : []),
          ...say.map((s) => ({
            text: `Say: “${s.text}”`,
            at: p?.beats.find((b) => b.id === s.beat)?.start,
          })),
          ...edits.map((e) => describeEdit(p, e)),
        ],
      });
    } catch (err) {
      const message = errorText(err);
      const stopped = /context canceled|killed/.test(message);
      finish({ text: stopped ? "Stopped." : message, failed: !stopped });
    } finally {
      off();
      setWish(null);
      active.current = false;
      setBusy(false);
    }
  };

  const apply = async (m: Message) => {
    if (!m.proposal || applying) return;
    setApplying(true);
    try {
      // The pictures were only for the person.
      onSaved(await Api.ApplyProposal(dir, gui.AgentProposal.createFrom({ ...m.proposal, looks: [] })));
      setMessages((list) => list.map((x) => (x.id === m.id ? { ...x, applied: true } : x)));
    } catch (err) {
      setMessages((list) => [
        ...list,
        { id: crypto.randomUUID(), role: "assistant", text: errorText(err), failed: true },
      ]);
    } finally {
      setApplying(false);
    }
  };

  const addPart = async (part: gui.NewPart) => {
    try {
      const approve = localStorage.getItem("approve") !== "no";
      await startPart(dir, gui.NewPart.createFrom({ ...part, engine, approve }));
    } catch (err) {
      setMessages((list) => [
        ...list,
        { id: crypto.randomUUID(), role: "assistant", text: errorText(err), failed: true },
      ]);
    }
  };

  const runtime = useExternalStoreRuntime<Message>({
    messages,
    isRunning: busy,
    convertMessage: (m) => ({ id: m.id, role: m.role, content: [{ type: "text", text: m.text }] }),
    onNew: async (m) => {
      const part = m.content[0];
      if (part?.type === "text") await ask(part.text);
    },
    onCancel: async () => {
      await Api.StopAgent();
    },
  });
  // biome-ignore lint/correctness/useExhaustiveDependencies: apply reads only what is listed
  const chat = useMemo(
    () => ({
      messages,
      revision,
      applying,
      apply: (m: Message) => void apply(m),
      addPart: (part: gui.NewPart) => void addPart(part),
      seconds: p?.beats.at(-1)?.end ?? 0,
      onSeek,
    }),
    [messages, revision, applying, onSeek, p],
  );

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <ChatContext.Provider value={chat}>
        <ThreadPrimitive.Root className="chat" aria-label="AI chat">
          <ThreadPrimitive.Viewport className="chat-view">
            {messages.length === 0 && (
              <div className="chat-welcome">
                <h3>What should we change?</h3>
                <button type="button" onClick={onAddPart}>
                  <FilmStrip size={16} /> Add the next part
                </button>
                <button type="button" onClick={() => onCreateVideo()}>
                  <Waveform size={16} /> Create a new video
                </button>
                {ideas.map(({ title, icon: Icon }) => (
                  <button key={title} type="button" onClick={() => void ask(title)}>
                    <Icon size={16} /> {title}
                  </button>
                ))}
              </div>
            )}
            <ThreadPrimitive.Messages components={{ UserMessage, AssistantMessage }} />
            <ThreadPrimitive.ScrollToBottom className="chat-down" aria-label="Scroll to the newest message">
              <ArrowDown size={16} />
            </ThreadPrimitive.ScrollToBottom>
          </ThreadPrimitive.Viewport>
          {account && !account.signedIn && (
            <div className="chat-account" role="status">
              {account.installed ? (
                <>
                  <span>
                    {signingIn
                      ? "Finish signing in in your browser…"
                      : signInError || `Sign in to ${engineName} to use the plan you already have.`}
                  </span>
                  <Button type="button" size="sm" disabled={signingIn} onClick={() => void signIn()}>
                    Sign in
                  </Button>
                </>
              ) : (
                <span>{engineName} is not installed on this computer.</span>
              )}
            </div>
          )}
          {wish && <AllowCard key={JSON.stringify(wish)} wish={wish} who={engineName} />}
          <ComposerPrimitive.Root className="chat-box">
            {full && (
              <p
                className="chat-context"
                data-full
                title={`${engineName} may read your files and run commands`}
              >
                <ShieldWarning size={14} weight="fill" />
                <span>Full access to this computer</span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  disabled={busy}
                  aria-label="Turn full access off"
                  title="Turn full access off"
                  onClick={() => setFull(false)}
                >
                  <X size={12} />
                </Button>
              </p>
            )}
            {about.length > 0 && (
              <p className="chat-context" title="Only this will change">
                <span>{describeSelection(p, about)}</span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label="Ask about the whole video instead"
                  title="Ask about the whole video instead"
                  onClick={onClearSelection}
                >
                  <X size={12} />
                </Button>
              </p>
            )}
            {attachFrame && (
              <p className="chat-context">
                <FrameCorners size={14} />
                <span>The current frame</span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label="Do not show it the frame"
                  onClick={() => setAttachFrame(false)}
                >
                  <X size={12} />
                </Button>
              </p>
            )}
            {own.map((name) => (
              <p key={name} className="chat-context">
                <ImageIcon size={14} />
                <span>{name}</span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Remove ${name}`}
                  onClick={() => {
                    onOwn(own.filter((x) => x !== name));
                    onFiles(files.filter((x) => fileName(x) !== name));
                  }}
                >
                  <X size={12} />
                </Button>
              </p>
            ))}
            {files
              .filter((f) => !own.includes(fileName(f)))
              .map((f) => (
                <p key={f} className="chat-context">
                  <FileAudio size={14} />
                  <span>{fileName(f)}</span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Remove ${fileName(f)}`}
                    onClick={() => onFiles(files.filter((x) => x !== f))}
                  >
                    <X size={12} />
                  </Button>
                </p>
              ))}
            <ComposerPrimitive.Input
              rows={1}
              maxRows={8}
              placeholder={
                own.length
                  ? "Where does it go? For example: where I say login"
                  : files.length
                    ? "What is it for? Your voice, music, a sound…"
                    : about.length
                      ? "What should change here?"
                      : "Ask for a change, or say what comes next…"
              }
              aria-label="Message to the AI"
            />
            <div className="chat-tools">
              <DropdownMenu>
                <DropdownMenuTrigger
                  disabled={busy}
                  aria-label="Add something"
                  title="Attach a file or a frame, add a part, or start a new video"
                  render={<Button type="button" variant="ghost" size="icon-sm" />}
                >
                  <Plus size={17} />
                </DropdownMenuTrigger>
                <DropdownMenuContent side="top" className="w-auto">
                  <DropdownMenuItem
                    onClick={() =>
                      void Api.PickAttachment()
                        .then((f) => f && onAttach(f))
                        .catch(() => {})
                    }
                  >
                    <Paperclip /> Attach a picture, clip or sound
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => setAttachFrame(true)}>
                    <FrameCorners /> Show it the current frame
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={onAddPart}>
                    <FilmStrip /> Add a part to this video
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onCreateVideo()}>
                    <FilmSlate /> Create a new video
                  </DropdownMenuItem>
                  {account?.full && !full && (
                    <DropdownMenuItem onClick={() => setAskFull(true)}>
                      <ShieldWarning /> Give {engineName} full access…
                    </DropdownMenuItem>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
              <AgentSelect
                engine={engine}
                accounts={accounts}
                onEngine={setEngine}
                title={account?.signedIn ? `Uses the ${engineName} account on this computer` : undefined}
                disabled={busy}
              />
              {messages.length > 0 && !busy && (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label="New chat"
                  title="New chat"
                  onClick={() => setMessages([])}
                >
                  <NotePencil />
                </Button>
              )}
              {busy ? (
                <ComposerPrimitive.Cancel className="chat-send" aria-label="Stop">
                  <Stop size={14} weight="fill" />
                </ComposerPrimitive.Cancel>
              ) : (
                <ComposerPrimitive.Send className="chat-send" aria-label="Send">
                  <ArrowUp size={16} weight="bold" />
                </ComposerPrimitive.Send>
              )}
            </div>
          </ComposerPrimitive.Root>
          {askFull && (
            <FullAccessDialog
              who={engineName}
              note={account?.note}
              onGive={() => setFull(true)}
              onClose={() => setAskFull(false)}
            />
          )}
        </ThreadPrimitive.Root>
      </ChatContext.Provider>
    </AssistantRuntimeProvider>
  );
}
