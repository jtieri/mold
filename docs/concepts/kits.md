# Kits

A kit is a set of template files that define a project's AI development workflow. When you run `mold new` or `mold init`, the selected kit determines which files are created.

## Built-in kits

### Original

The default kit. Provides a standard Claude Code workflow with markdown-based task tracking.

**Files generated:**

- `CLAUDE.md` -- project instructions for Claude Code
- `.claude/settings.json` -- Claude Code settings with allowed commands
- `docs/TODO.md` -- markdown task list
- `.repomixignore` -- files excluded from Repomix context
- `repomix.config.json` -- Repomix configuration
- `.claude/commands/review.md` -- `/review` slash command
- `.claude/commands/test.md` -- `/test` slash command
- `.claude/commands/doc.md` -- `/doc` slash command
- `.claude/commands/refactor.md` -- `/refactor` slash command

**Select it:** `mold new my-app` (default) or `mold new my-app --kit original`

### Beads

Git-backed issue tracking via the `bd` CLI. Designed for developers who want structured issue management stored in their git history.

**Files generated:**

- `CLAUDE.md` -- project instructions for Claude Code
- `.claude/settings.json` -- Claude Code settings
- `.repomixignore` -- Repomix exclusions
- `repomix.config.json` -- Repomix configuration
- `.claude/commands/feature.md` -- `/feature` slash command
- `.claude/commands/fix.md` -- `/fix` slash command
- `.claude/commands/review.md` -- `/review` slash command
- `.claude/commands/session-start.md` -- `/session-start` slash command
- `.claude/commands/session-end.md` -- `/session-end` slash command

**Select it:** `mold new my-app --beads` or `mold new my-app --kit beads`

## Custom kits

You can create your own kits with custom template files. See [mold kit](../commands/kit.md) for registration and management.

A custom kit is a directory containing:

1. **`kit.toml`** -- metadata file (required):
    ```toml
    name = "my-kit"
    description = "My custom project template"
    ```

2. **Template files** -- any files you want rendered into new projects. Templates support Go `text/template` syntax with variables like `{{ .ProjectName }}`, `{{ .Author }}`, and `{{ .TechStack }}`.

### Registering a custom kit

```sh
mold kit add ~/my-kits/react-kit
```

### Using a custom kit

```sh
mold new my-app --kit react-kit
```

### Setting as default

```sh
mold config set default-kit react-kit
```

## Both kits include

Regardless of which kit you choose, both built-in kits generate:

- `CLAUDE.md` with project instructions
- `.claude/settings.json` with allowed commands
- `.repomixignore` and `repomix.config.json` for Repomix
- Claude Code slash commands

The difference is in the workflow philosophy: Original uses markdown TODOs, Beads uses git-backed issue tracking.
