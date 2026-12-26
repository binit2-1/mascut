package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Engine is an agent Mascut can ask.
type Engine struct {
	ID      string
	Name    string // what people call it
	Program string
	Web     bool     // it can search the web
	Full    bool     // Mascut knows how to give it full access
	Main    string   // the model for planning, or "" for the agent's own default
	Quick   string   // the model for simple, frequent checks
	Login   []string // the command that signs in by opening the browser, if any
	Note    string   // something to know before using it

	call    func(r Request, model, work string) (call, error)
	read    func(line []byte, out *reply, on func(Event))
	sees    func(model string) bool
	signed  func(ctx context.Context) (in bool, plan string)
	models  func(ctx context.Context) ([]ModelInfo, error)
	trouble func(line string) string // reads what it logs, and says why it is stopped
	forget  func(session string)     // deletes what it keeps of a question
}

// call is one run of an agent's program.
type call struct {
	args  []string
	stdin string
	env   []string
}

// reply is what is read out of a run.
type reply struct{ answer, problem, session string }

func always(string) bool { return true }

// role is who the agent is told it is.
func role(full bool) string {
	if full {
		return systemFull
	}
	return system
}

// doing shows a command or file as one short line, so the person can follow
// what an agent with full access does.
func doing(what, detail string) Event {
	detail = strings.Join(strings.Fields(detail), " ")
	if r := []rune(detail); len(r) > 160 {
		detail = string(r[:160]) + "…"
	}
	return Event{"tool", strings.TrimSpace(what + " " + detail)}
}

// CanFull reports whether an agent can get full access.
func CanFull(engine string) bool {
	e, err := find(engine)
	return err == nil && e.Full
}

var known = []*Engine{&claude, &codex, &antigravity, &opencode}

// Engines are all agents Mascut can work with, also those not installed, and
// the ones the person described in the settings folder.
func Engines() []*Engine { return append(append([]*Engine{}, known...), described()...) }

// IDs lists them for a help text.
func IDs() string {
	var ids []string
	for _, e := range Engines() {
		ids = append(ids, e.ID)
	}
	return strings.Join(ids, " | ")
}

func find(engine string) (*Engine, error) {
	engine = Resolve(engine)
	for _, e := range Engines() {
		if e.ID == engine {
			return e, nil
		}
	}
	return nil, fmt.Errorf("there is no agent called %q. Choose one of: %s", engine, IDs())
}

// Resolve turns the names people use for an agent into its id.
func Resolve(engine string) string {
	id := strings.ToLower(strings.TrimSpace(engine))
	if full := map[string]string{"": "claude", "claude-code": "claude", "agy": "antigravity", "gemini": "antigravity", "open-code": "opencode"}[id]; full != "" {
		return full
	}
	return id
}

// Check says what is wrong with an agent's name, if anything.
func Check(engine string) error { _, err := find(engine); return err }

// Name is what people call an agent.
func Name(engine string) string {
	if e, err := find(engine); err == nil {
		return e.Name
	}
	return engine
}

// ModelInfo is a model an agent offers.
type ModelInfo struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Pictures bool     `json:"pictures"` // it can look at pictures
	Free     bool     `json:"free"`
	Efforts  []string `json:"efforts,omitempty"`
}

// Models lists what an agent offers, where it can tell.
func Models(ctx context.Context, engine string) ([]ModelInfo, error) {
	e, err := find(engine)
	if err != nil {
		return nil, err
	}
	if e.models == nil {
		return nil, nil
	}
	if !installed(e.Program) {
		return nil, fmt.Errorf("%s is not installed on this computer", e.Name)
	}
	if all := listed(e.ID, e.models); len(all) > 0 {
		return all, nil
	}
	return e.models(ctx) // for its error
}

// Choice is the models a person chose for an agent. Empty: Mascut's own choice.
type Choice struct {
	Main  string `json:"main,omitempty"`
	Quick string `json:"quick,omitempty"`
}

func settings() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "mascut", "models.json")
}

var choosing sync.Mutex

func choices() map[string]Choice {
	all := map[string]Choice{}
	if data, err := os.ReadFile(settings()); err == nil {
		_ = json.Unmarshal(data, &all)
	}
	return all
}

// Chosen is what the person chose for an agent.
func Chosen(engine string) Choice { return choices()[Resolve(engine)] }

// Choose sets the models of an agent.
func Choose(engine string, c Choice) error {
	if err := Check(engine); err != nil {
		return err
	}
	if settings() == "" {
		return errors.New("this computer has no settings folder")
	}
	choosing.Lock()
	defer choosing.Unlock()
	all := choices()
	if c == (Choice{}) {
		delete(all, Resolve(engine))
	} else {
		all[Resolve(engine)] = c
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(settings()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(settings(), append(data, '\n'), 0o644)
}

// Model is the model a request runs on, or "" for the agent's own default.
// MASCUT_<AGENT>_MODEL and MASCUT_<AGENT>_FAST_MODEL come first, then what the
// person chose, then Mascut's own choice. Without a quick model, simple checks
// run on the main one.
func Model(engine, tier string) string {
	e, err := find(engine)
	if err != nil {
		return ""
	}
	key := "MASCUT_" + strings.ToUpper(strings.ReplaceAll(e.ID, "-", "_"))
	c := Chosen(engine)
	first := func(all ...string) string {
		for _, m := range all {
			if m != "" {
				return m
			}
		}
		return ""
	}
	main := first(os.Getenv(key+"_MODEL"), c.Main)
	if tier == Fast {
		if m := first(os.Getenv(key+"_FAST_MODEL"), c.Quick, e.Quick); m != "" {
			return m
		}
	}
	if main = first(main, e.Main); main == "" && e.ID == "opencode" {
		main = freeModel(tier)
	}
	return main
}
