// justi runs just recipes, and asks for the arguments you left out.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime/debug"
	"strings"
)

// version is set at release time by GoReleaser (-ldflags -X main.version=…).
var version = ""

// versionString is the release version, else the module version Go records
// for `go install`, else "dev".
func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return "dev"
}

var overrideRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*=`)

func main() {
	just := os.Getenv("JUSTI_JUST")
	if just == "" {
		just = "just"
	}
	bin, err := exec.LookPath(just)
	if err != nil {
		fail(fmt.Errorf("cannot find %q: %w", just, err))
	}

	// justi's own version goes to stderr, so `just --version` output on
	// stdout stays what scripts expect.
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-V") {
		fmt.Fprintln(os.Stderr, "justi", versionString())
	}

	args, err := resolve(bin, os.Args[1:])
	if errors.Is(err, errCancelled) {
		os.Exit(130)
	}
	if err != nil {
		fail(err)
	}
	if err := run(bin, args); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "justi:", err)
	os.Exit(1)
}

// resolve returns the arguments for the real just. Whatever it doesn't
// understand, it returns untouched.
func resolve(bin string, argv []string) ([]string, error) {
	force := len(argv) > 0 && argv[0] == "-i"
	if force {
		argv = argv[1:]
	}
	if !interactive() {
		if force {
			return nil, errors.New("-i needs a terminal")
		}
		return argv, nil
	}

	overrides, rest := splitOverrides(argv)
	if len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
		return argv, nil
	}

	recipes, err := loadRecipes(bin)
	if err != nil {
		// Let just report a missing or broken justfile itself.
		return argv, nil
	}

	var recipe *Recipe
	var given []string
	if len(rest) == 0 {
		if recipe, err = pick(recipes); err != nil {
			return nil, err
		}
		force = true
	} else {
		recipe, given = find(recipes, rest[0]), rest[1:]
		if recipe == nil || !wantsForm(recipe, given, force) {
			return argv, nil
		}
	}

	prefix := append(append([]string{}, overrides...), recipe.Path)
	fields := newFields(recipe, len(given))
	if len(fields) == 0 {
		return append(prefix, given...), nil
	}
	args, err := runForm(recipe, prefix, given, fields)
	if err != nil {
		return nil, err
	}
	fmt.Fprintln(os.Stderr, dim("$ just "+quoteAll(args)))
	return args, nil
}

func splitOverrides(argv []string) (overrides, rest []string) {
	i := 0
	for i < len(argv) && overrideRe.MatchString(argv[i]) {
		i++
	}
	return argv[:i], argv[i:]
}

// wantsForm reports whether to ask: when something required is missing, or
// when forced and there is still something to fill in.
func wantsForm(r *Recipe, given []string, force bool) bool {
	for _, a := range given {
		if strings.HasPrefix(a, "-") {
			return false
		}
	}
	required, positional := 0, 0
	missingOption := false
	for _, p := range r.Params {
		switch {
		case p.isOption():
			missingOption = missingOption || p.required()
		default:
			positional++
			if p.required() {
				required++
			}
		}
	}
	if len(given) > positional {
		return false
	}
	return force || missingOption || len(given) < required
}
