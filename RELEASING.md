# Releasing Mascut

## Which number changes

Versions are MAJOR.MINOR.PATCH, for example 0.3.0.

| Number | When | Examples |
|---|---|---|
| PATCH (0.3.**1**) | Only fixes | A bug, clearer wording, a newer bundled FFmpeg or Whisper, packaging |
| MINOR (0.**4**.0) | Something new people can use | A mood, a command, a voice service, a supported system, a window |
| MAJOR (**1**.0.0) | See below | |

- **Before 1.0** a change that breaks something also only raises MINOR. The notes then start with "Breaking" and say what to do.
- **1.0.0** comes when all three are true: Windows is tested on a real PC, a licence is chosen, and projects made with older versions still open.
- **After 1.0**, MAJOR means that old projects, characters, commands or settings stop working without a manual step.
- Several changes at once: the biggest one decides, and the numbers after it go back to 0.
- No new version for documentation, tests, studies in the skill, or clean-up alone.
- `version` in `plan.json` is something else. It changes only when the file format does.

## When

- **At once:** a crash, lost work, a security problem, or an installer that does not work.
- **Otherwise:** when a finished feature is on `main`, or a few fixes have collected.
- A published version is never replaced. A mistake in 0.3.0 is fixed in 0.3.1.

## Steps

1. Look at the commits since the last tag (`git log $(git describe --tags --abbrev=0)..`). Choose the number and write down why.
2. Change it in `gui/wails.json` (and `gui/frontend/package.json`). `make check-version` stops if that version was published already.
   All tests and editor checks pass.
3. `make dist`. Install the packages on a fresh Ubuntu and a fresh Arch, make a video there, and try the Windows installer in Wine.
4. Write short notes: new, fixed, breaking, known problems.
5. **Ask the owner once**, then commit, tag (`v0.3.0`), push, upload the installers with their checksums, and compare the uploads with the
   files here.
