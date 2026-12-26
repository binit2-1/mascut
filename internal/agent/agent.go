// Package agent asks a coding agent installed on this computer (Claude Code,
// Codex, Antigravity, OpenCode or one described by the person) one question and streams what it is doing while it works. The agent
// gets no access to files or commands: Mascut does the work itself. Only where
// the person switched on full access may it use the computer like in a terminal.
package agent

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Event is something worth showing while the agent works.
type Event struct {
	Kind string `json:"kind"` // step | thinking | text | search | tool (what it does on the computer, with full access); while a video is made also project | script | plan | ask
	Text string `json:"text"` // thinking and text arrive in pieces, to be joined
}

// Request is one question.
type Request struct {
	Engine string // the id of one of Engines
	System string // guides that stay the same from question to question: agents that can keep them, do
	Prompt string
	Images []string // PNG or JPEG files to look at
	Web    bool     // may search the web, if the agent can
	Effort string   // "", low, medium, high
	Full   bool     // may read files and run commands: only when the person switched it on
	Dir    string   // with Full: where it works and puts new files
	Tier   string   // "" for the engine's own default model, Fast for simple checks
}

// Fast is the tier for simple, frequent checks (choosing between pictures,
// fixing a list of style problems): a cheaper model does them as well.
const Fast = "fast"

// Ask runs the agent and returns its final answer. on may be nil.
func Ask(ctx context.Context, r Request, on func(Event)) (string, error) {
	if on == nil {
		on = func(Event) {}
	}
	e, err := find(r.Engine)
	if err != nil {
		return "", err
	}
	if !installed(e.Program) {
		return "", fmt.Errorf("%s is not installed on this computer", e.Name)
	}
	if r.Full && !e.Full {
		return "", fmt.Errorf("%s cannot get full access from Mascut", e.Name)
	}
	model := Model(r.Engine, r.Tier)
	if len(r.Images) > 0 && !e.sees(model) {
		return "", &Blind{e.Name, model}
	}
	// An empty working folder keeps the project's own agent instructions out.
	work, err := os.MkdirTemp("", "mascut-agent-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	if r.System != "" && e.ID != "claude" { // first, so that a provider may recognise it again
		r.Prompt = r.System + "\n\n" + r.Prompt
	}
	c, err := e.call(r, model, work)
	if err != nil {
		return "", err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := proc.CommandContext(ctx, e.Program, c.args...)
	cmd.Env = append(os.Environ(), c.env...)
	cmd.Dir = work
	if r.Full && r.Dir != "" {
		cmd.Dir = r.Dir
	}
	cmd.Stdin = strings.NewReader(c.stdin)
	cmd.WaitDelay = 3 * time.Second // do not wait for its helpers when stopped
	said := &tail{}
	cmd.Stderr = said
	var out reply
	if e.trouble != nil { // it would hang instead of ending
		cmd.Stderr = &watch{to: said, see: func(line string) {
			if why := e.trouble(line); why != "" {
				said.stopped(why)
				stop()
			}
		}}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start %s: %w", e.Name, err)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64<<10), 16<<20)
	for scanner.Scan() {
		e.read(scanner.Bytes(), &out, on)
	}
	if err := scanner.Err(); err != nil && said.reason() == "" && ctx.Err() == nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return "", err
	}
	runErr := cmd.Wait()
	if out.session != "" && e.forget != nil {
		e.forget(out.session)
	}
	if why := said.reason(); why != "" {
		return "", fmt.Errorf("%s: %s", e.Name, why)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if out.problem != "" && len(out.problem) < 300 {
		return "", fmt.Errorf("%s: %s", e.Name, out.problem)
	}
	if runErr != nil || out.problem != "" {
		return "", fmt.Errorf("%s could not answer. %s", e.Name, why(said.String()))
	}
	if strings.TrimSpace(out.answer) == "" {
		return "", errors.New("the AI sent an empty answer. Try again")
	}
	return strings.TrimSpace(out.answer), nil
}

// Blind is the error for pictures given to a model that cannot see. The
// callers then do without: by titles, notes and the checks of the program.
type Blind struct{ Name, Model string }

func (b *Blind) Error() string {
	return fmt.Sprintf("%s cannot look at pictures with the model %s", b.Name, b.Model)
}

// Sees reports whether a request of this tier may have pictures.
func Sees(engine, tier string) bool {
	e, err := find(engine)
	return err == nil && e.sees(Model(engine, tier))
}

// Searches reports whether the agent can search the web itself.
func Searches(engine string) bool {
	e, err := find(engine)
	return err == nil && e.Web
}

// JSON finds the JSON object in an answer, with or without a code fence.
func JSON(answer string) (string, bool) {
	from, to := strings.Index(answer, "{"), strings.LastIndex(answer, "}")
	if from < 0 || to < from {
		return "", false
	}
	return answer[from : to+1], true
}

// tail keeps the end of what a program prints.
type tail struct {
	mu  sync.Mutex
	b   []byte
	end string // why it was stopped
}

func (t *tail) stopped(why string) { t.mu.Lock(); defer t.mu.Unlock(); t.end = why }

func (t *tail) reason() string { t.mu.Lock(); defer t.mu.Unlock(); return t.end }

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if n := len(t.b) - 4096; n > 0 {
		t.b = t.b[n:]
	}
	return len(p), nil
}

func (t *tail) String() string { t.mu.Lock(); defer t.mu.Unlock(); return string(t.b) }

// watch looks at every line a program prints while it runs.
type watch struct {
	to   *tail
	line []byte
	see  func(string)
}

func (w *watch) Write(p []byte) (int, error) {
	for _, c := range p {
		if c != '\n' {
			w.line = append(w.line, c)
			continue
		}
		w.see(string(w.line))
		w.line = w.line[:0]
	}
	return w.to.Write(p)
}

// why turns the last words of a failed AI command into something to act on.
func why(said string) string {
	low := strings.ToLower(said)
	for _, sign := range []string{"read-only file system", "permission denied", "operation not permitted"} {
		if strings.Contains(low, sign) {
			return "It may not write its own files here, which happens inside another agent's sandbox: run this command outside of the sandbox"
		}
	}
	return "Check that it is installed and signed in"
}
