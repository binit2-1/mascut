package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/gui"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/publish"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/sound"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/update"
	"github.com/wrenlyte/mascut/internal/voice"
)

// App is bound to the frontend. Each method is a thin call into
// internal/gui, so all logic is shared with the CLI and unit-tested there.
// Only the native dialogs and events live here.
type App struct {
	ctx          context.Context // ends when the window closes
	stop         context.CancelFunc
	jobs         sync.WaitGroup // long work that has something to clean up
	svc          *gui.Service
	exportMu     sync.Mutex
	exportCancel context.CancelFunc
	agentMu      sync.Mutex
	agentCancel  context.CancelFunc
	recordMu     sync.Mutex
	recordStop   context.CancelFunc
}

var audioFiles = []runtime.FileFilter{{DisplayName: "Audio or video", Pattern: "*.wav;*.mp3;*.m4a;*.aac;*.ogg;*.opus;*.flac;*.mp4;*.mov;*.mkv;*.webm"}}

func NewApp() *App { return &App{svc: gui.New()} }

func (a *App) startup(ctx context.Context) {
	a.ctx, a.stop = context.WithCancel(ctx)
	go func() {
		if err := skill.Refresh(); err != nil { // the agents' copy, where one is installed
			fmt.Fprintln(os.Stderr, "mascut: the skill was not refreshed:", err)
		}
	}()
}

// shutdown runs when the window was closed. An export or a draft in the middle
// ends its hidden Chromes and removes its half-made file before Mascut is gone.
func (a *App) shutdown(context.Context) {
	a.stop()
	ended := make(chan struct{})
	go func() { a.jobs.Wait(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second): // the next start cleans up the rest
	}
}

func (a *App) Settings() gui.Settings                          { return a.svc.Settings() }
func (a *App) SaveSettings(s gui.Settings) error               { return a.svc.SaveSettings(s) }
func (a *App) NewVersion(current string) *update.Release       { return a.svc.NewVersion(a.ctx, current) }
func (a *App) SkipVersion(version string) error                { return a.svc.SkipVersion(version) }
func (a *App) UpdateNotice() bool                              { return a.svc.UpdateNotice() }
func (a *App) SetUpdateNotice(on bool) error                   { return a.svc.SetUpdateNotice(on) }
func (a *App) Themes() ([]gui.ThemeInfo, error)                { return a.svc.Themes() }
func (a *App) CaptionStyles() ([]theme.CaptionStyle, error)    { return a.svc.CaptionStyles() }
func (a *App) Formats() []plan.FormatSpec                      { return a.svc.Formats() }
func (a *App) OpenProject(dir string) (gui.ProjectInfo, error) { return a.svc.OpenProject(dir) }
func (a *App) RecentProjects() []gui.ProjectInfo               { return a.svc.RecentProjects() }
func (a *App) ProjectPoster(dir string) (string, error) {
	return a.svc.ProjectPoster(a.ctx, dir)
}
func (a *App) ForgetProject(dir string) error                { return a.svc.ForgetProject(dir) }
func (a *App) SetFormat(dir, format string) error            { return a.svc.SetFormat(dir, format) }
func (a *App) PreviewDoc(dir string) (string, error)         { return a.svc.PreviewDoc(dir) }
func (a *App) LoadEditor(dir string) (gui.EditResult, error) { return a.svc.LoadEditor(dir) }
func (a *App) ApplyEdit(dir string, e plan.Edit) (gui.EditResult, error) {
	return a.svc.ApplyEdit(dir, e)
}
func (a *App) ApplyEdits(dir string, edits []plan.Edit) (gui.EditResult, error) {
	return a.svc.ApplyEdits(dir, edits)
}
func (a *App) RestorePlan(dir, planJSON string) (gui.EditResult, error) {
	return a.svc.RestorePlan(dir, planJSON)
}
func (a *App) ApplyAtRevision(dir, revision string, edits []plan.Edit) (gui.EditResult, error) {
	return a.svc.ApplyAtRevision(dir, revision, edits)
}
func (a *App) RestoreAtRevision(dir, revision, planJSON string) (gui.EditResult, error) {
	return a.svc.RestoreAtRevision(dir, revision, planJSON)
}
func (a *App) ProposeEdits(dir string, q gui.AgentRequest) (gui.AgentProposal, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.AgentProposal{}, err
	}
	defer done()
	return a.svc.Propose(ctx, dir, q, func(e agent.Event) {
		runtime.EventsEmit(a.ctx, "agent:event", e)
	})
}

// ApplyProposal makes the changes the AI suggested.
func (a *App) ApplyProposal(dir string, p gui.AgentProposal) (gui.EditResult, error) {
	return a.svc.ApplyProposal(a.ctx, dir, p)
}

// PickAudio asks for the recording a new video is made from.
func (a *App) PickAudio() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose your recording", Filters: audioFiles})
}

// PickBackground chooses a picture or video to put behind everything.
func (a *App) PickBackground() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a background",
		Filters: []runtime.FileFilter{{DisplayName: "Pictures and video", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.svg;*.gif;*.mp4;*.mov;*.m4v;*.webm"}}})
}

// CreateVideo makes a whole first draft from a recording or a line of text. Its
// progress arrives as "create:event"; StopAgent stops it.
func (a *App) CreateVideo(v gui.NewVideo) (gui.ProjectInfo, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.ProjectInfo{}, err
	}
	defer done()
	return a.svc.CreateVideo(ctx, v, func(e agent.Event) {
		runtime.EventsEmit(a.ctx, "create:event", e)
	})
}

// ExtendVideo adds a part to a video, and CarryOn goes on with one that was
// stopped. Both report their progress like CreateVideo.
func (a *App) ExtendVideo(dir string, n gui.NewPart) (gui.ProjectInfo, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.ProjectInfo{}, err
	}
	defer done()
	return a.svc.ExtendVideo(ctx, dir, n, a.createEvent)
}
func (a *App) CarryOn(dir, engine string, approve bool) (gui.ProjectInfo, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.ProjectInfo{}, err
	}
	defer done()
	return a.svc.CarryOn(ctx, dir, engine, approve, a.createEvent)
}
func (a *App) createEvent(e agent.Event)                          { runtime.EventsEmit(a.ctx, "create:event", e) }
func (a *App) PartCost(dir string, n gui.NewPart) (string, error) { return a.svc.PartCost(dir, n) }
func (a *App) Unfinished(dir string) string                       { return a.svc.Unfinished(dir) }
func (a *App) GiveUp(dir string) error                            { return a.svc.GiveUp(dir) }

// Characters are the drawn figures that can speak a narration. Making one
// reports its progress as "character:event"; StopAgent stops it.
func (a *App) Characters() ([]gui.CharacterInfo, error)    { return a.svc.Characters() }
func (a *App) CharacterMoods() []character.MoodInfo        { return a.svc.CharacterMoods() }
func (a *App) SampleCharacter() (gui.CharacterInfo, error) { return a.svc.SampleCharacter() }
func (a *App) RemoveCharacter(id string) error             { return a.svc.RemoveCharacter(id) }
func (a *App) RenameCharacter(id, name string) (gui.CharacterInfo, error) {
	return a.svc.RenameCharacter(id, name)
}

// PickDrawing chooses the SVG or picture a character or a mood is made from.
func (a *App) PickDrawing() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a drawing",
		Filters: []runtime.FileFilter{{DisplayName: "SVG and pictures", Pattern: "*.svg;*.png;*.jpg;*.jpeg;*.webp"}}})
}
func (a *App) NewCharacter(file, name, engine string, redraw bool) (gui.CharacterInfo, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.CharacterInfo{}, err
	}
	defer done()
	return a.svc.NewCharacter(ctx, file, name, engine, redraw, a.characterEvent)
}
func (a *App) DrawCharacter(about, file, engine string) (gui.Sketch, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.Sketch{}, err
	}
	defer done()
	return a.svc.DrawCharacter(ctx, about, file, engine, a.characterEvent)
}
func (a *App) ChangeMood(id, mood, remark, engine string) (gui.CharacterInfo, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return gui.CharacterInfo{}, err
	}
	defer done()
	return a.svc.ChangeMood(ctx, id, mood, remark, engine, a.characterEvent)
}
func (a *App) characterEvent(e agent.Event) { runtime.EventsEmit(a.ctx, "character:event", e) }
func (a *App) MoodPicture(id, mood, file string) (gui.CharacterInfo, error) {
	return a.svc.MoodPicture(a.ctx, id, mood, file)
}
func (a *App) AddCharacter(dir, revision, id, mood string, at float64) (gui.EditResult, error) {
	return a.svc.AddCharacter(dir, revision, id, mood, at)
}

// AnswerCreate answers the question an "ask" event put. "" skips it.
func (a *App) AnswerCreate(text string) { a.svc.AnswerCreate(text) }

// AnswerAllow answers an "allow" event of the chat: may this be captured?
func (a *App) AnswerAllow(yes bool) { a.svc.AnswerAllow(yes) }

// ReviewCreate approves what a "review" event showed, or asks for a change.
func (a *App) ReviewCreate(d draft.Decision) { a.svc.ReviewCreate(d) }

// Drafting is the progress of a video that is still being made, or nil.
func (a *App) Drafting(dir string) *project.Drafting { return a.svc.Drafting(dir) }

// startAgent lets one AI job run at a time.
func (a *App) startAgent() (context.Context, func(), error) {
	a.agentMu.Lock()
	defer a.agentMu.Unlock()
	if a.agentCancel != nil {
		return nil, nil, fmt.Errorf("the AI is still busy with something else")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.agentCancel = cancel
	a.jobs.Add(1)
	return ctx, func() {
		defer a.jobs.Done()
		cancel()
		a.agentMu.Lock()
		a.agentCancel = nil
		a.agentMu.Unlock()
	}, nil
}

// The publish kit: titles, description, tags, subtitles and thumbnails.
func (a *App) PublishKit(dir string) (*publish.Ready, error) { return a.svc.PublishKit(dir) }
func (a *App) SaveKit(dir string, k publish.Kit) (*publish.Ready, error) {
	return a.svc.SaveKit(dir, k)
}
func (a *App) MakeKit(dir, engine, change string) (*publish.Ready, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return nil, err
	}
	defer done()
	return a.svc.MakeKit(ctx, dir, engine, change, a.publishEvent)
}
func (a *App) Thumbnails(dir string) ([]gui.Thumb, error) { return a.svc.Thumbnails(a.ctx, dir) }
func (a *App) MakeThumbnails(dir string, o publish.ThumbOptions) ([]gui.Thumb, error) {
	ctx, done, err := a.startAgent()
	if err != nil {
		return nil, err
	}
	defer done()
	return a.svc.MakeThumbnails(ctx, dir, o, a.publishEvent)
}
func (a *App) publishEvent(e agent.Event) { runtime.EventsEmit(a.ctx, "publish:event", e) }

// AgentModels lists the models of an agent, AgentChoice and ChooseModels say
// which of them Mascut uses.
func (a *App) AgentModels(engine string) ([]agent.ModelInfo, error) {
	return a.svc.AgentModels(a.ctx, engine)
}
func (a *App) AgentChoice(engine string) gui.AgentChoice        { return a.svc.AgentChoice(engine) }
func (a *App) ChooseModels(engine string, c agent.Choice) error { return a.svc.ChooseModels(engine, c) }

// AgentAccounts and SignInAgent use the sign-in Claude Code and Codex already
// have on this computer. Mascut stores nothing about it.
func (a *App) AgentAccounts() []agent.Account { return a.svc.AgentAccounts(a.ctx) }
func (a *App) SignInAgent(engine string) ([]agent.Account, error) {
	err := agent.SignIn(a.ctx, engine)
	return a.svc.AgentAccounts(a.ctx), err
}

func (a *App) StopAgent() {
	a.agentMu.Lock()
	defer a.agentMu.Unlock()
	if a.agentCancel != nil {
		a.agentCancel()
	}
}

func (a *App) SaveCaptionWords(dir, revision string, words []transcript.Word) (gui.EditResult, error) {
	return a.svc.SaveCaptionWords(dir, revision, words)
}

func (a *App) PickFont(dir, revision string, target plan.Ref) (gui.FontImport, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Import and apply font",
		Filters: []runtime.FileFilter{{DisplayName: "Font files", Pattern: "*.ttf;*.otf;*.woff;*.woff2"}},
	})
	if err != nil {
		return gui.FontImport{}, err
	}
	return a.svc.ImportFont(dir, revision, file, target)
}

func (a *App) PickMedia(dir, revision string) (gui.EditResult, error) {
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Import project media",
		Filters: []runtime.FileFilter{{DisplayName: "Images, video and audio", Pattern: picturesAndClips + ";*.mp3;*.wav;*.m4a;*.ogg;*.flac"}},
	})
	if err != nil {
		return gui.EditResult{}, err
	}
	return a.ImportMedia(dir, revision, files)
}

const picturesAndClips = "*.png;*.jpg;*.jpeg;*.webp;*.svg;*.heic;*.avif;*.gif;*.mp4;*.mov;*.m4v;*.webm;*.mkv"

// PickOwn chooses pictures and clips for a new video, or a folder of them.
func (a *App) PickOwn(folder bool) ([]string, error) {
	if folder {
		dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a folder with your pictures and clips"})
		if dir == "" {
			return []string{}, err
		}
		return []string{dir}, err
	}
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose your pictures and clips",
		Filters: []runtime.FileFilter{{DisplayName: "Pictures and clips", Pattern: picturesAndClips}}})
	return append([]string{}, files...), err
}
func (a *App) OwnFiles(paths []string) gui.OwnFiles         { return a.svc.OwnFiles(paths) }
func (a *App) MediaNotes(dir string) ([]*media.File, error) { return a.svc.MediaNotes(dir) }
func (a *App) SetMediaNote(dir, id string, n gui.MediaNote) ([]*media.File, error) {
	return a.svc.SetMediaNote(dir, id, n)
}

// RecordWays says what this computer can film.
func (a *App) RecordWays() gui.RecordWays { return a.svc.RecordWays() }

// Record films a website, the person's project, a program or the screen. It
// says what it does as "record:event"; StopRecording stops it.
func (a *App) Record(r gui.Recording) ([]string, error) {
	ctx, stop := context.WithCancel(a.ctx)
	defer stop()
	a.recordMu.Lock()
	if a.recordStop != nil {
		a.recordMu.Unlock()
		return nil, errors.New("something is being recorded already")
	}
	a.recordStop = stop
	a.jobs.Add(1)
	defer a.jobs.Done()
	a.recordMu.Unlock()
	defer func() { a.recordMu.Lock(); a.recordStop = nil; a.recordMu.Unlock() }()
	if r.What == "screen" { // Mascut itself is not what they want to show
		runtime.WindowMinimise(a.ctx)
		defer runtime.WindowUnminimise(a.ctx)
	}
	return a.svc.Record(ctx, r, func(s string) { runtime.EventsEmit(a.ctx, "record:event", s) })
}

// StopRecording ends Record without a result.
func (a *App) StopRecording() {
	a.recordMu.Lock()
	defer a.recordMu.Unlock()
	if a.recordStop != nil {
		a.recordStop()
	}
}

// PickFolder chooses a folder, for example a project to film.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose the folder of your project"})
}

// PickAttachment chooses something to send with a message to the AI.
func (a *App) PickAttachment() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Attach a picture, a clip, a recording or a song",
		Filters: []runtime.FileFilter{{DisplayName: "Pictures, video and audio", Pattern: picturesAndClips + ";*.mp3;*.wav;*.m4a;*.ogg;*.flac;*.aac;*.opus"}}})
}

// UseBackground puts a file behind the whole video, or behind one shot.
func (a *App) UseBackground(dir, revision, file string, shot plan.Ref) (gui.EditResult, error) {
	return a.svc.UseBackground(dir, revision, file, shot)
}

func (a *App) ImportMedia(dir, revision string, files []string) (gui.EditResult, error) {
	return a.svc.ImportMedia(dir, revision, files)
}
func (a *App) MediaBase() (string, error)          { return a.svc.MediaBase() }
func (a *App) Voice(dir string) (gui.Voice, error) { return a.svc.Voice(dir) }

// WatchProject reloads the editor when something else (an agent, a text
// editor) changes the project: it emits "plan:changed" with the folder.
func (a *App) WatchProject(dir string) {
	a.svc.Watch(dir, func() { runtime.EventsEmit(a.ctx, "plan:changed", dir) })
}
func (a *App) SetCaptionStyle(dir, captionID string) error {
	return a.svc.SetCaptionStyle(dir, captionID)
}

// PickProject asks for a video Mascut exported (or a project's plan.json)
// and opens the project behind it.
func (a *App) PickProject() (gui.ProjectInfo, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Open a video you made in Mascut, or a project's plan.json",
		DefaultDirectory: a.svc.Settings().SaveFolder,
		Filters: []runtime.FileFilter{
			{DisplayName: "Mascut videos and projects", Pattern: "*.mp4;plan.json"},
		},
	})
	if err != nil || file == "" {
		return gui.ProjectInfo{}, fmt.Errorf("nothing chosen")
	}
	return a.svc.OpenPath(file)
}

// CreateProject asks where to put the new project (starting in the save
// folder, if set) and creates it there.
func (a *App) CreateProject(title, format string) (gui.ProjectInfo, error) {
	parent, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Where should the new project folder go?",
		DefaultDirectory:     a.svc.Settings().SaveFolder,
		CanCreateDirectories: true,
	})
	if err != nil || parent == "" {
		return gui.ProjectInfo{}, fmt.Errorf("no folder chosen")
	}
	return a.svc.NewProject(parent, title, format)
}

// PickProjectFolder lets the New Project dialog choose a location without
// creating anything yet.
func (a *App) PickProjectFolder() (string, error) {
	parent, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Where should the new project folder go?",
		DefaultDirectory:     a.svc.Settings().SaveFolder,
		CanCreateDirectories: true,
	})
	if err != nil || parent == "" {
		return "", fmt.Errorf("no folder chosen")
	}
	return parent, nil
}

// CreateProjectAt creates the project inside a folder the dialog already chose.
func (a *App) CreateProjectAt(parent, title, format string) (gui.ProjectInfo, error) {
	if parent == "" {
		return a.CreateProject(title, format)
	}
	return a.svc.NewProject(parent, title, format)
}

// PickSaveFolder sets the default export folder.
func (a *App) PickSaveFolder() (gui.Settings, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Default folder for exported videos", CanCreateDirectories: true})
	if err != nil || dir == "" {
		return a.svc.Settings(), fmt.Errorf("no folder chosen")
	}
	if err := a.svc.SetSaveFolder(dir); err != nil {
		return a.svc.Settings(), err
	}
	return a.svc.Settings(), nil
}

// ClearSaveFolder goes back to asking where to save on every export.
func (a *App) ClearSaveFolder() (gui.Settings, error) {
	err := a.svc.SetSaveFolder("")
	return a.svc.Settings(), err
}

// Export renders the project. Without a default save folder it asks where
// to save first. Progress is sent as "export:progress" events {done, total}.
func (a *App) Export(dir string) (string, error) {
	return a.ExportVideo(dir, "final")
}

func (a *App) CancelExport() {
	a.exportMu.Lock()
	defer a.exportMu.Unlock()
	if a.exportCancel != nil {
		a.exportCancel()
	}
}

func (a *App) ExportVideo(dir, quality string) (string, error) {
	a.exportMu.Lock()
	if a.exportCancel != nil {
		a.exportMu.Unlock()
		return "", fmt.Errorf("an export is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.exportCancel = cancel
	a.jobs.Add(1)
	defer a.jobs.Done()
	a.exportMu.Unlock()
	defer func() {
		cancel()
		a.exportMu.Lock()
		a.exportCancel = nil
		a.exportMu.Unlock()
	}()

	out, err := a.svc.ExportPath(dir)
	if err != nil {
		return "", err
	}
	if out == "" {
		info, err := a.svc.OpenProject(dir)
		if err != nil {
			return "", err
		}
		out, err = runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           "Export video",
			DefaultFilename: gui.Slug(info.Title) + "-" + info.Format + ".mp4",
			Filters:         []runtime.FileFilter{{DisplayName: "MP4 video", Pattern: "*.mp4"}},
		})
		if err != nil || out == "" {
			return "", fmt.Errorf("export cancelled")
		}
		if filepath.Ext(out) == "" {
			out += ".mp4"
		}
	}
	path, err := a.svc.ExportContext(ctx, dir, out, quality, func(done, total int) {
		runtime.EventsEmit(a.ctx, "export:progress", map[string]int{"done": done, "total": total})
	})
	if errors.Is(err, context.Canceled) {
		return "", fmt.Errorf("export cancelled")
	}
	return path, err
}

// RevealFile opens the folder containing path in the file manager.
func (a *App) RevealFile(path string) {
	if goruntime.GOOS == "windows" { // Wails opens only web addresses there
		_ = proc.Command("explorer", filepath.Dir(path)).Start()
		return
	}
	runtime.BrowserOpenURL(a.ctx, proc.FileURL(filepath.Dir(path)))
}

func (a *App) Setup(dir string) (gui.Setup, error) { return a.svc.Setup(dir) }
func (a *App) SaveScript(dir, text string) error   { return a.svc.SaveScript(dir, text) }
func (a *App) SyncToNarration(dir string) error    { return a.svc.SyncToNarration(dir) }

func (a *App) VoiceEngines() []voice.Engine { return a.svc.VoiceEngines() }
func (a *App) Voices(engine, language string) ([]voice.Voice, error) {
	return a.svc.Voices(a.ctx, engine, language)
}
func (a *App) VoiceSample(c voice.Choice) (string, error)       { return a.svc.VoiceSample(a.ctx, c) }
func (a *App) SetVoice(c voice.Choice) error                    { return a.svc.SetVoice(c) }
func (a *App) Connections() []gui.Connection                    { return a.svc.Connections() }
func (a *App) SaveKey(id, key string) ([]gui.Connection, error) { return a.svc.SaveKey(id, key) }
func (a *App) CheckKey(id string) (string, error)               { return a.svc.CheckKey(a.ctx, id) }
func (a *App) FindMedia(query, kind, source string) (gui.FoundMedia, error) {
	return a.svc.FindMedia(a.ctx, query, kind, source)
}
func (a *App) AddFound(dir, ref string, at float64, over bool) (gui.EditResult, error) {
	return a.svc.AddFound(dir, ref, at, over)
}

// Sound effects, music and dropped audio files.
func (a *App) SoundLibrary(query string) []gui.SoundGroup { return a.svc.SoundLibrary(query) }
func (a *App) SoundData(id string) (string, error)        { return a.svc.SoundData(id) }
func (a *App) AddSound(dir, what string, at float64) (gui.EditResult, error) {
	return a.svc.AddSound(dir, what, at)
}
func (a *App) ClickSounds(dir string) (gui.EditResult, error)   { return a.svc.ClickSounds(dir) }
func (a *App) ShortenPauses(dir string) (gui.EditResult, error) { return a.svc.ShortenPauses(dir) }
func (a *App) Shout(dir, beat string, voices int) (gui.EditResult, error) {
	return a.svc.Shout(dir, beat, voices)
}
func (a *App) SetMusic(dir, what string) (gui.EditResult, error) { return a.svc.SetMusic(dir, what) }
func (a *App) Songs(dir, query string) gui.SongList              { return a.svc.Songs(dir, query) }
func (a *App) FindAudio(query, kind string) (gui.FoundMedia, error) {
	return a.svc.FindAudio(query, kind)
}
func (a *App) GuessAudio(file string) (gui.AudioGuess, error) { return a.svc.GuessAudio(file) }
func (a *App) UseAudio(dir, file, as string, at float64, clean, line string) (gui.UsedAudio, error) {
	return a.svc.UseAudio(a.ctx, dir, file, as, at, clean, line)
}
func (a *App) KeepSound(file, name, use string) (sound.Entry, error) {
	return a.svc.KeepSound(file, name, use)
}
func (a *App) ForgetSound(id string) error { return a.svc.ForgetSound(id) }

// OpenKeyPage and OpenFoundPage open only addresses the Go side knows.
func (a *App) OpenKeyPage(id string) {
	if page := a.svc.KeyPage(id); page != "" {
		runtime.BrowserOpenURL(a.ctx, page)
	}
}
func (a *App) OpenFoundPage(ref string) {
	if page := a.svc.FoundPage(ref); page != "" {
		runtime.BrowserOpenURL(a.ctx, page)
	}
}

// GenerateVoice reads the script aloud with the chosen voice.
func (a *App) GenerateVoice(dir string, c voice.Choice) error {
	return a.svc.GenerateVoice(a.ctx, dir, c)
}

// ImportNarration asks for a recording of the script, or of one line, and
// puts it into the project. It returns what changed.
func (a *App) ImportNarration(dir, clean, line string) (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose your narration recording",
		Filters: audioFiles,
	})
	if err != nil || file == "" {
		return "", fmt.Errorf("no file chosen")
	}
	return a.svc.ImportNarration(a.ctx, dir, file, clean, line)
}
