# mold config

Manage mold's global configuration.

## Usage

```sh
mold config <subcommand> [args]
```

## Subcommands

### `config set`

Set a configuration value.

```sh
mold config set <key> <value>
```

### `config get`

Read a single configuration value.

```sh
mold config get <key>
```

### `config list`

Show all configuration values.

```sh
mold config list
```

### `config reset`

Restore all settings to defaults.

```sh
mold config reset
```

## Valid keys

| Key | Default | Description |
|-----|---------|-------------|
| `default_kit` | `original` | Kit used when `--beads`/`--kit` is not passed |
| `default_stack` | `bare` | Stack used when `--stack` is not passed |
| `author` | (empty) | Author name injected into templates |
| `git_init` | `true` | Whether `mold new` runs `git init` |
| `tools` | `claude` | Comma-separated default AI tools |

## Examples

Set your default stack and tools:

```sh
mold config set default-stack go
mold config set tools claude,cursor,aider
```

Check the current default kit:

```sh
mold config get default-kit
```

```
original
```

List all settings:

```sh
mold config list
```

```
default_kit     = original
default_stack   = bare
author          =
git_init        = true
tools           = claude
```

Reset everything:

```sh
mold config reset
```

## Config file location

Configuration is stored at `~/.config/mold/config.toml`. The file is created automatically on first use.

## See also

- [Configuration](../configuration.md) -- full config file reference
