package main

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// optional is a JSON value that may be null, a string, or an expression
// (which just dumps as an array).
type optional struct {
	Set     bool
	Literal bool
	Str     string
}

func (o *optional) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	o.Set = true
	o.Literal = json.Unmarshal(b, &o.Str) == nil
	return nil
}

type Param struct {
	Name    string
	Kind    string // singular, plus or star
	Default optional
	Help    optional
	Pattern optional
	Long    optional
	Short   optional
	Value   optional
}

func (p Param) isOption() bool { return p.Long.Set || p.Short.Set }
func (p Param) variadic() bool { return p.Kind == "plus" || p.Kind == "star" }
func (p Param) required() bool { return !p.Default.Set && p.Kind != "star" && !p.Value.Set }

type Recipe struct {
	Path    string `json:"-"`
	Name    string
	Doc     optional
	Private bool
	Params  []Param `json:"parameters"`
}

type module struct {
	Recipes map[string]*Recipe
	Aliases map[string]struct{ Target json.RawMessage }
	Modules map[string]*module
}

type recipeSet struct {
	list    []*Recipe
	aliases map[string]string
}

func loadRecipes(bin string) (recipeSet, error) {
	cmd := exec.Command(bin, "--dump", "--dump-format", "json")
	out, err := cmd.Output()
	if err != nil {
		return recipeSet{}, err
	}
	return parseDump(out)
}

func parseDump(b []byte) (recipeSet, error) {
	var m module
	set := recipeSet{aliases: map[string]string{}}
	if err := json.Unmarshal(b, &m); err != nil {
		return set, err
	}
	set.collect(&m, "")
	sort.Slice(set.list, func(i, j int) bool { return set.list[i].Path < set.list[j].Path })
	return set, nil
}

func (s *recipeSet) collect(m *module, prefix string) {
	for name, r := range m.Recipes {
		r.Path = prefix + name
		s.list = append(s.list, r)
	}
	for name, a := range m.Aliases {
		var target string
		if json.Unmarshal(a.Target, &target) == nil {
			s.aliases[prefix+name] = prefix + target
		}
	}
	for name, sub := range m.Modules {
		s.collect(sub, prefix+name+"::")
	}
}

func find(s recipeSet, name string) *Recipe {
	if target, ok := s.aliases[name]; ok {
		name = target
	}
	for _, r := range s.list {
		if r.Path == name {
			return r
		}
	}
	return nil
}

var literalRe = regexp.MustCompile(`^(?:[\p{L}\p{N} _/:@,=-]|\\[.+-])+$`)

// choices turns a plain a|b|c pattern into its values. Real regexes return nil.
func choices(pattern string) []string {
	for _, open := range []string{"(?:", "("} {
		if strings.HasPrefix(pattern, open) && strings.HasSuffix(pattern, ")") {
			pattern = pattern[len(open) : len(pattern)-1]
			break
		}
	}
	parts := strings.Split(pattern, "|")
	if len(parts) < 2 {
		return nil
	}
	var out []string
	for _, p := range parts {
		if p == "" { // `a|b|` also allows nothing
			out = append(out, "")
			continue
		}
		if !literalRe.MatchString(p) {
			return nil
		}
		out = append(out, strings.ReplaceAll(p, `\`, ""))
	}
	return out
}
