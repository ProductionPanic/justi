package main

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

type fieldKind int

const (
	textField fieldKind = iota
	choiceField
	multiField
	flagField
)

type choice struct {
	label string
	value string
	unset bool // leave it to just's own default
}

type field struct {
	param   Param
	kind    fieldKind
	text    []rune
	cursor  int // text position, or the highlighted choice
	choices []choice
	picked  []bool // multiField
	on      bool   // flagField
	re      *regexp.Regexp
}

// newFields makes a field for each parameter that isn't already given.
func newFields(r *Recipe, given int) []*field {
	var out []*field
	for _, p := range r.Params {
		if !p.isOption() && given > 0 {
			given--
			continue
		}
		out = append(out, newField(p))
	}
	return out
}

func newField(p Param) *field {
	f := &field{param: p}
	if p.isOption() && p.Value.Set {
		f.kind = flagField
		return f
	}
	var values []string
	if p.Pattern.Literal {
		f.re, _ = regexp.Compile(`^(?:` + p.Pattern.Str + `)$`)
		values = choices(p.Pattern.Str)
	}
	switch {
	case values == nil:
		f.text = []rune(p.Default.Str)
		f.cursor = len(f.text)
	case p.variadic():
		f.kind = multiField
		f.picked = make([]bool, len(values))
		for i, v := range values {
			f.choices = append(f.choices, choice{label: v, value: v})
			f.picked[i] = p.Default.Literal && v == p.Default.Str
		}
	default:
		f.kind = choiceField
		if p.Default.Set && !(p.Default.Literal && slices.Contains(values, p.Default.Str)) {
			f.choices = append(f.choices, choice{label: "(default)", unset: true})
		}
		for _, v := range values {
			label := v
			if v == "" {
				label = "(none)"
			}
			if p.Default.Literal && v == p.Default.Str {
				f.cursor = len(f.choices)
			}
			f.choices = append(f.choices, choice{label: label, value: v})
		}
	}
	return f
}

// result returns the field's values; isDefault means they can be left out.
func (f *field) result() (values []string, isDefault bool, err error) {
	p := f.param
	switch f.kind {
	case flagField:
		return nil, !f.on, nil
	case choiceField:
		c := f.choices[f.cursor]
		return []string{c.value}, c.unset || (p.Default.Literal && c.value == p.Default.Str), nil
	case multiField:
		for i, c := range f.choices {
			if f.picked[i] {
				values = append(values, c.value)
			}
		}
	default:
		text := string(f.text)
		switch {
		case p.Default.Literal && text == p.Default.Str:
			return []string{text}, true, nil
		case text == "" && p.Default.Set && !p.Default.Literal:
			return nil, true, nil
		case p.variadic():
			if values, err = splitWords(text); err != nil {
				return nil, false, err
			}
		case text == "" && p.required():
			return nil, false, errors.New("fill this in")
		default:
			values = []string{text}
		}
	}
	if len(values) == 0 {
		if p.required() {
			return nil, false, errors.New("fill this in")
		}
		return nil, true, nil
	}
	if p.variadic() && p.Default.Literal && len(values) == 1 && values[0] == p.Default.Str {
		return values, true, nil
	}
	if f.re != nil {
		for _, v := range values {
			if !f.re.MatchString(v) {
				return values, false, errors.New("must match " + p.Pattern.Str)
			}
		}
	}
	return values, false, nil
}

// buildArgs puts the command together. Trailing defaults are left out. On an
// error it also returns the index of the field to fix.
func buildArgs(prefix, given []string, fields []*field) (args []string, bad int, err error) {
	bad = -1
	note := func(i int, e error) {
		if err == nil {
			bad, err = i, e
		}
	}
	var positional []string
	keep := 0
	pending := -1 // a skipped computed default
	args = slices.Clone(prefix)
	for i, f := range fields {
		values, isDefault, e := f.result()
		if e != nil {
			note(i, e)
			continue
		}
		p := f.param
		if p.isOption() {
			if !isDefault {
				args = append(args, optionArgs(p, values)...)
			}
			continue
		}
		if isDefault && !p.Default.Literal {
			if pending < 0 {
				pending = i
			}
			continue
		}
		positional = append(positional, values...)
		if !isDefault {
			if pending >= 0 {
				note(pending, errors.New("needs a value, because "+p.Name+" is set"))
			}
			keep = len(positional)
		}
	}
	args = append(args, given...)
	return append(args, positional[:keep]...), bad, err
}

func optionArgs(p Param, values []string) (out []string) {
	if p.Value.Set {
		if p.Long.Set {
			return []string{"--" + p.Long.Str}
		}
		return []string{"-" + p.Short.Str}
	}
	for _, v := range values {
		if p.Long.Set {
			out = append(out, "--"+p.Long.Str+"="+v)
		} else {
			out = append(out, "-"+p.Short.Str, v)
		}
	}
	return out
}

// splitWords splits like a shell does, with quotes but without expansion.
// Backslashes are kept, so Windows paths survive.
func splitWords(s string) ([]string, error) {
	var out []string
	var word strings.Builder
	var quote rune
	inWord := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			if inWord {
				out = append(out, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote")
	}
	if inWord {
		out = append(out, word.String())
	}
	return out, nil
}

var safeRe = regexp.MustCompile(`^[A-Za-z0-9_./:=@%+,-]+$`)

func quoteAll(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if safeRe.MatchString(a) {
			out[i] = a
		} else {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(out, " ")
}
