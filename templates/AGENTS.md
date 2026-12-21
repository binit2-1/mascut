# Mascut video workspace (Codex and other agents)

This folder holds Mascut video projects. To make or edit a video, use the `mascut-video` skill in
`.claude/skills/mascut-video/` (read SKILL.md first, then its references). Run `mascut help` for the CLI.

- `plan.json` in each project is the source of truth; never edit `build/`.
- To change a video that already has a plan, use `mascut timeline`, `mascut edit` and `mascut frame` (the skill's
  `references/editing.md`): the human may be watching in the Mascut editor, and each command is a checked, undoable change.
- Never edit `.claude/skills/mascut-video/references/lessons.md` or `SKILL.md`; `mascut learn` proposes changes and the human approves them.
- Never publish or post anything. API keys live in env vars; never print or ask for them.
