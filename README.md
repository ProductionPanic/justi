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
