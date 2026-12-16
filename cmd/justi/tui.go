package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

var errCancelled = errors.New("cancelled")

func style(code, s string) string { return "\x1b[" + code + "m" + s + "\x1b[0m" }
func dim(s string) string         { return style("2", s) }
func bold(s string) string        { return style("1", s) }
func accent(s string) string      { return style("36", s) }
func inverse(s string) string     { return style("7", s) }
func red(s string) string         { return style("31", s) }

// Named keys. Typed text arrives as the rune itself.
const (
	keyUp    = "up"
	keyDown  = "down"
	keyLeft  = "left"
	keyRight = "right"
	keyEnter = "enter"
	keyEsc   = "esc"
	keyBack  = "backspace"
	keyTab   = "tab"
	keyBTab  = "shift+tab"
	keyClear = "ctrl+u"
	keyHome  = "home"
	keyEnd   = "end"
	keyDel   = "delete"
)

var sequences = map[string]string{
	"A": keyUp, "B": keyDown, "C": keyRight, "D": keyLeft,
	"Z": keyBTab, "H": keyHome, "F": keyEnd, "3~": keyDel, "1~": keyHome, "4~": keyEnd,
}

func parseKeys(b []byte) (keys []string) {
	for len(b) > 0 {
		if b[0] == 0x1b {
			if len(b) > 2 && (b[1] == '[' || b[1] == 'O') {
				end := 2
				for end < len(b)-1 && (b[end] < 0x40 || b[end] > 0x7e) {
					end++
				}
				if k := sequences[string(b[2:end+1])]; k != "" {
					keys = append(keys, k)
				}
				b = b[end+1:]
				continue
			}
			keys = append(keys, keyEsc)
			b = b[1:]
			continue
		}
		r, n := utf8.DecodeRune(b)
		b = b[n:]
		switch {
		case r == 3 || r == 4:
			keys = append(keys, keyEsc)
		case r == '\r' || r == '\n':
			keys = append(keys, keyEnter)
		case r == '\t':
			keys = append(keys, keyTab)
		case r == 8 || r == 127:
			keys = append(keys, keyBack)
		case r == 21:
			keys = append(keys, keyClear)
		case r == 1:
			keys = append(keys, keyHome)
		case r == 5:
			keys = append(keys, keyEnd)
		case r >= 32:
			keys = append(keys, string(r))
		}
	}
	return keys
}

// clip cuts a line to the terminal width, not counting colour codes, so a
// line never wraps and pushes the rest of the view down.
func clip(s string, width int) string {
	var b strings.Builder
	n, inCode := 0, false
	for _, r := range s {
		switch {
		case r == 0x1b:
			inCode = true
			b.WriteRune(r)
		case inCode:
			inCode = r != 'm'
			b.WriteRune(r)
		case n < width-1:
			b.WriteRune(r)
			n++
		}
	}
	return b.String()
}

// loop draws the view on the alternate screen of stderr until the key
// handler is done, so the shell's own screen is left as it was.
func loop(view func(width, height int) []string, key func(string) (done bool, err error)) error {
	restore, err := makeRaw()
	if err != nil {
		return err
	}
	defer restore()
	out := os.Stderr
	// Enter the alternate screen and hide the cursor; undo both on the way out.
	fmt.Fprint(out, "\x1b[?1049h\x1b[?25l")
	defer fmt.Fprint(out, "\x1b[?25h\x1b[?1049l")

	buf := make([]byte, 1024)
	for {
		w, h := termSize()
		lines := view(w, h)
		if len(lines) > h {
			lines = lines[:h]
		}
		var b strings.Builder
		b.WriteString("\x1b[H")
		for i, l := range lines {
			if i > 0 {
				b.WriteString("\r\n")
			}
			b.WriteString(clip(l, w) + "\x1b[K")
		}
		b.WriteString("\x1b[J")
		fmt.Fprint(out, b.String())

		n, err := os.Stdin.Read(buf)
		if err != nil {
			return errCancelled
		}
		for _, k := range parseKeys(buf[:n]) {
			if done, err := key(k); done || err != nil {
				return err
			}
		}
	}
}

func pick(s recipeSet) (*Recipe, error) {
	var all []*Recipe
	nameWidth := 0
	for _, r := range s.list {
		if r.Private || strings.HasPrefix(r.Name, "_") || r.Path == "default" {
			continue
		}
		all = append(all, r)
		nameWidth = max(nameWidth, len(r.Path))
	}
	filter, cursor := "", 0
	matches := all
	update := func() {
		matches, cursor = nil, 0
		var inDoc []*Recipe
		q := strings.ToLower(filter)
		for _, r := range all {
			if strings.Contains(strings.ToLower(r.Path), q) {
				matches = append(matches, r)
			} else if strings.Contains(strings.ToLower(r.Doc.Str), q) {
				inDoc = append(inDoc, r)
			}
		}
		matches = append(matches, inDoc...)
	}
	view := func(_, h int) []string {
		lines := []string{accent("just ") + filter + inverse(" ")}
		rows := max(h-2, 1)
		start := max(0, cursor-rows+1)
		for i := start; i < min(start+rows, len(matches)); i++ {
			r := matches[i]
			name := fmt.Sprintf("%-*s", nameWidth, r.Path)
			if i == cursor {
				lines = append(lines, accent("› "+name)+"  "+r.Doc.Str)
			} else {
				lines = append(lines, "  "+name+"  "+dim(r.Doc.Str))
			}
		}
		if len(matches) == 0 {
			lines = append(lines, dim("  no recipe matches"))
		}
		return append(lines, dim(fmt.Sprintf("  %d/%d · type to filter · enter choose · esc cancel", len(matches), len(all))))
	}
	err := loop(view, func(k string) (bool, error) {
		switch k {
		case keyEsc:
			return true, errCancelled
		case keyEnter:
			return len(matches) > 0, nil
		case keyUp, keyBTab:
			cursor = max(cursor-1, 0)
		case keyDown, keyTab:
			cursor = max(min(cursor+1, len(matches)-1), 0)
		case keyClear:
			filter = ""
			update()
		case keyBack:
			if r := []rune(filter); len(r) > 0 {
				filter = string(r[:len(r)-1])
				update()
			}
		default:
			if utf8.RuneCountInString(k) == 1 {
				filter += k
				update()
			}
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return matches[cursor], nil
}

func runForm(r *Recipe, prefix, given []string, fields []*field) ([]string, error) {
	active, showError := 0, false
	labelWidth := 0
	for _, f := range fields {
		labelWidth = max(labelWidth, len(f.param.Name))
	}
	view := func(w, h int) []string {
		args, bad, err := buildArgs(prefix, given, fields)
		lines := []string{bold("just " + quoteAll(append(append([]string{}, prefix...), given...)))}
		if r.Doc.Str != "" {
			lines = append(lines, dim(r.Doc.Str))
		}
		lines = append(lines, "")
		rows := max(h-7, 1)
		start := max(0, active-rows+1)
		for i := start; i < min(start+rows, len(fields)); i++ {
			f := fields[i]
			label := fmt.Sprintf("%-*s  ", labelWidth, f.param.Name)
			if i == active {
				label = accent("› " + label)
			} else {
				label = "  " + label
			}
			line := label + f.view(i == active, w-labelWidth-5)
			if showError && i == bad {
				line += "  " + red(err.Error())
			} else if f.param.Help.Str != "" {
				line += "  " + dim(f.param.Help.Str)
			}
			lines = append(lines, line)
		}
		return append(lines, "", dim("$ just "+quoteAll(args)), dim(hint(fields, active)))
	}
	err := loop(view, func(k string) (bool, error) {
		switch k {
		case keyEsc:
			return true, errCancelled
		case keyUp, keyBTab:
			active = max(active-1, 0)
		case keyDown, keyTab:
			active = min(active+1, len(fields)-1)
		case keyEnter:
			if active < len(fields)-1 {
				active++
				return false, nil
			}
			_, bad, err := buildArgs(prefix, given, fields)
			if err == nil {
				return true, nil
			}
			showError, active = true, bad
		default:
			fields[active].key(k)
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	args, _, err := buildArgs(prefix, given, fields)
	return args, err
}

func hint(fields []*field, active int) string {
	s := "enter next"
	if active == len(fields)-1 {
		s = "enter run"
	}
	switch fields[active].kind {
	case choiceField, flagField:
		s = "←→ choose · " + s
	case multiField:
		s = "←→ move · space toggle · " + s
	}
	if len(fields) > 1 {
		s = "↑↓ field · " + s
	}
	return s + " · esc cancel"
}

func (f *field) key(k string) {
	switch f.kind {
	case flagField:
		if k == keyLeft || k == keyRight || k == " " {
			f.on = !f.on
		}
	case choiceField, multiField:
		n := len(f.choices)
		switch k {
		case keyLeft:
			f.cursor = (f.cursor + n - 1) % n
		case keyRight:
			f.cursor = (f.cursor + 1) % n
		case " ":
			if f.kind == multiField {
				f.picked[f.cursor] = !f.picked[f.cursor]
			}
		}
	default:
		switch k {
		case keyLeft:
			f.cursor = max(f.cursor-1, 0)
		case keyRight:
			f.cursor = min(f.cursor+1, len(f.text))
		case keyHome:
			f.cursor = 0
		case keyEnd:
			f.cursor = len(f.text)
		case keyClear:
			f.text, f.cursor = nil, 0
		case keyBack:
			if f.cursor > 0 {
				f.cursor--
				f.text = append(f.text[:f.cursor:f.cursor], f.text[f.cursor+1:]...)
			}
		case keyDel:
			if f.cursor < len(f.text) {
				f.text = append(f.text[:f.cursor:f.cursor], f.text[f.cursor+1:]...)
			}
		default:
			if r := []rune(k); len(r) == 1 {
				f.text = append(f.text[:f.cursor:f.cursor], append(r, f.text[f.cursor:]...)...)
				f.cursor++
			}
		}
	}
}

func (f *field) view(active bool, width int) string {
	switch f.kind {
	case flagField:
		if f.on {
			return "no " + inverse(" yes ")
		}
		return inverse(" no ") + " yes"
	case choiceField, multiField:
		// Scroll so that the highlighted choice stays visible.
		start, used := f.cursor, 0
		for i := f.cursor; i >= 0; i-- {
			used += utf8.RuneCountInString(f.choices[i].label) + 5
			if i < f.cursor && used > width {
				break
			}
			start = i
		}
		var parts []string
		for i := start; i < len(f.choices); i++ {
			label := f.choices[i].label
			if f.kind == multiField {
				if f.picked[i] {
					label = "✓ " + label
				} else {
					label = "· " + label
				}
			}
			if i == f.cursor && (active || f.kind == choiceField) {
				parts = append(parts, inverse(" "+label+" "))
			} else {
				parts = append(parts, " "+label+" ")
			}
		}
		return strings.Join(parts, "")
	}
	if !active {
		if len(f.text) == 0 {
			return dim(f.placeholder())
		}
		return string(f.text)
	}
	if f.cursor == len(f.text) {
		s := string(f.text) + inverse(" ")
		if len(f.text) == 0 {
			s += dim(f.placeholder())
		}
		return s
	}
	return string(f.text[:f.cursor]) + inverse(string(f.text[f.cursor])) + string(f.text[f.cursor+1:])
}

func (f *field) placeholder() string {
	switch {
	case f.param.required():
		return "required"
	case f.param.Default.Set && !f.param.Default.Literal:
		return "computed default"
	case f.param.variadic():
		return "optional, space-separated"
	}
	return "optional"
}
