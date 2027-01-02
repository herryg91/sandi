# Sandi: notes for agents

Everything in this repository is written in English.

@AGENTS.md

## Keep `docs/` up to date

`docs/` describes the system **as it is built today**. `specs/` holds the design and the reasons
behind it. When the two differ, `docs/` describes the code and links to the spec.

After any implementation work (a task, a phase, or a `/speckit-implement` run), update `docs/` in
the same change, before reporting the work as done:

| Path | What goes there |
|---|---|
| `docs/features/` | One page per user-facing feature: what it does, how to use it, its limits |
| `docs/howitwork/` | How a mechanism works, in plain language: encryption, unlock, save, sealing, auto-lock |
| `docs/system/` | Architecture, packages and layers, build, tests, platform notes |
| `docs/CONVENTIONS.md`, `docs/vault-format.md`, `docs/threat-model.md` | The coding conventions, the file format and the threat model, as the plan describes |
| `docs/glossary.md` | Every new term the change introduces |
| `docs/README.md` | The index: a link to every page |

- Describe what the code does now, not what is planned. Link to `specs/` for the why.
- If a change makes a page wrong, fix that page in the same commit.
- No secrets, real passwords, personal data or local paths in `docs/`.
