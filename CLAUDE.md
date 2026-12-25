# Databasus

@AGENTS.md

This is the craibo fork. It keeps Google Drive storage, which upstream removed. Read [`docs/fork-google-drive.md`](docs/fork-google-drive.md) before merging upstream, releasing, or changing storage code.

`backend/`, `frontend/`, `website/` and `assets/readme/` each have their own `AGENTS.md`, loaded through the `CLAUDE.md` beside it.

Repository skills live in `.agents/skills/`. Claude Code does not discover them here, so when `AGENTS.md` names a skill, read `.agents/skills/<name>/SKILL.md`.

The review gate is an OpenCode plugin and does not run in Claude Code.
