# justi

Runs `just` recipes and asks for the arguments you left out. One binary, no dependencies, no config.

## Install

On macOS or Linux, with [Homebrew](https://brew.sh) (this also installs `just`):

```bash
brew install productionpanic/tap/justi
```

With Go 1.24+:

```bash
go install github.com/ProductionPanic/justi/cmd/justi@latest
```

Or download a binary for Linux, macOS or Windows from the
[releases page](https://github.com/ProductionPanic/justi/releases).

Optionally, in your shell config:

```bash
alias just=justi
```

## Use

| Command | What happens |
| --- | --- |
| `justi lab` | A required argument is missing, so you get a form |
| `justi apk` | Nothing required is missing, so it runs right away |
| `justi -i apk` | Form for the optional arguments too |
| `justi -i sign= apk` | Variable overrides are kept |
| `justi` | Recipe picker, type to filter |
| anything else | Goes to `just` unchanged, as does everything without a terminal (CI, pipes) |

Esc or Ctrl+C cancels with exit code 130. `justi --version` prints justi's version, then just's. Set `JUSTI_JUST` to use another `just` binary.

## Examples

With this justfile:

```just
# Deploy to an environment
[arg('env', pattern='dev|staging|prod', help='Where to deploy')]
[arg('dry', long='dry-run', value='true', help='Only show what would change')]
deploy env dry="false":
    echo "deploying to {{env}} (dry run: {{dry}})"

# Build for one or more platforms
[arg('targets', pattern='linux|macos|windows')]
build +targets:
    echo "building {{targets}}"

# Tag a release
[arg('version', pattern='\d+\.\d+\.\d+', help='Like 1.2.0')]
release version notes="":
    echo "releasing {{version}} {{notes}}"
```

| You type | What happens |
| --- | --- |
| `justi deploy` | `env` is missing: pick `dev`, `staging` or `prod` |
| `justi deploy staging` | Runs right away, same as `just deploy staging` |
| `justi -i deploy staging` | Form with `env` set to `staging`, plus the `--dry-run` yes/no |
| `justi build` | Tick one or more of `linux`, `macos` and `windows` |
| `justi release` | Type a version; `1.2` is refused before anything runs |
| `justi` | Pick `build`, `deploy` or `release` from a list, then fill in its form |
| `justi --list` | Goes to `just --list` unchanged |

After a form, justi prints the command it runs, so you can copy it for next
time:

    $ just deploy --dry-run prod

## Fields

They come from the `[arg]` attributes in the justfile (`pattern` needs just 1.45, the rest 1.46):

- `pattern="a|b|c"`: pick one, or several for a variadic parameter
- any other `pattern`: text, checked before running
- `long`/`short` with `value`: a yes/no flag
- `help`: shown next to the field
- no attribute: plain text, with the default filled in

## Limits

- Forms are for one recipe at a time. Arguments starting with `-` are passed through without a form.
- Recipes in modules are found as `mod::recipe`, not `mod recipe`.
