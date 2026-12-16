package main

import (
	"reflect"
	"testing"
)

const dump = `{"aliases":{"l":{"target":"lab"}},"modules":{"web":{"aliases":{},"modules":{},"recipes":{
 "up":{"name":"up","doc":null,"private":false,"parameters":[]}}}},"recipes":{
 "lab":{"name":"lab","doc":"Open a lab","private":false,"parameters":[
  {"name":"name","kind":"singular","default":null,"pattern":"fire|table|room","help":"Which lab"},
  {"name":"preset","kind":"singular","default":"1","pattern":null}]},
 "dist":{"name":"dist","doc":null,"private":false,"parameters":[
  {"name":"targets","kind":"star","default":null,"pattern":"windows|linux|macos"}]},
 "bump":{"name":"bump","doc":null,"private":false,"parameters":[
  {"name":"version","kind":"singular","default":null,"pattern":"\\d+\\.\\d+"},
  {"name":"code","kind":"singular","default":""},
  {"name":"note","kind":"singular","default":["evaluate","date"]},
  {"name":"extra","kind":"singular","default":""}]},
 "sim":{"name":"sim","doc":null,"private":false,"parameters":[
  {"name":"runs","kind":"singular","default":"2000","long":"runs","short":null,"value":null},
  {"name":"fast","kind":"singular","default":"","long":"fast","short":"f","value":"yes"},
  {"name":"log","kind":"singular","default":null}]}}}`

func load(t *testing.T) recipeSet {
	t.Helper()
	s, err := parseDump([]byte(dump))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFind(t *testing.T) {
	s := load(t)
	if r := find(s, "l"); r == nil || r.Path != "lab" {
		t.Error("alias not found")
	}
	if find(s, "web::up") == nil {
		t.Error("module recipe not found")
	}
	if find(s, "nope") != nil {
		t.Error("found a recipe that doesn't exist")
	}
}

func TestWantsForm(t *testing.T) {
	s := load(t)
	for _, c := range []struct {
		recipe string
		given  []string
		force  bool
		want   bool
	}{
		{"lab", nil, false, true},
		{"lab", []string{"fire"}, false, false},
		{"lab", []string{"fire"}, true, true},
		{"dist", nil, false, false},
		{"dist", nil, true, true},
		{"web::up", []string{"lab"}, false, false},
		{"sim", []string{"--runs", "3"}, false, false},
	} {
		if got := wantsForm(find(s, c.recipe), c.given, c.force); got != c.want {
			t.Errorf("%s %q force=%v: got %v", c.recipe, c.given, c.force, got)
		}
	}
}

func TestChoices(t *testing.T) {
	for in, want := range map[string][]string{
		"a|b":         {"a", "b"},
		"(dev|prod)":  {"dev", "prod"},
		`1\.0|2\.0`:   {"1.0", "2.0"},
		"a|":          {"a", ""},
		`\d+`:         nil,
		`\d+|x`:       nil,
		"(a|b)c(d|e)": nil,
		"a.c|b":       nil,
		"single":      nil,
	} {
		if got := choices(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q", in, got)
		}
	}
}

func TestBuildArgs(t *testing.T) {
	s := load(t)
	build := func(name string, texts ...string) ([]string, int, error) {
		r := find(s, name)
		fields := newFields(r, 0)
		for i, text := range texts {
			fields[i].text = []rune(text)
		}
		return buildArgs([]string{name}, nil, fields)
	}
	check := func(got []string, err error, want ...string) {
		t.Helper()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("got %q (%v), want %q", got, err, want)
		}
	}

	got, _, err := build("bump", "1.2", "", "", "")
	check(got, err, "bump", "1.2")
	got, _, err = build("bump", "1.2", "", "today", "")
	check(got, err, "bump", "1.2", "", "today")
	if _, bad, err := build("bump", "1.2", "", "", "x"); err == nil || bad != 2 {
		t.Errorf("skipped computed default: bad=%d err=%v", bad, err)
	}
	if _, bad, err := build("bump", "nope"); err == nil || bad != 0 {
		t.Error("pattern not enforced")
	}
	if _, _, err := build("bump"); err == nil {
		t.Error("required not enforced")
	}

	r := find(s, "sim")
	fields := newFields(r, 0)
	fields[0].text, fields[1].on, fields[2].text = []rune("50"), true, []rune("a b")
	got, _, err = buildArgs([]string{"sim"}, nil, fields)
	check(got, err, "sim", "--runs=50", "--fast", "a b")

	fields = newFields(find(s, "dist"), 0)
	got, _, err = buildArgs([]string{"dist"}, nil, fields)
	check(got, err, "dist")
	fields[0].picked[0], fields[0].picked[2] = true, true
	got, _, err = buildArgs([]string{"dist"}, nil, fields)
	check(got, err, "dist", "windows", "macos")
}

func TestWords(t *testing.T) {
	got, err := splitWords(`--runs 20  "a b" C:\x ''`)
	if want := []string{"--runs", "20", "a b", `C:\x`, ""}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q %v", got, err)
	}
	if _, err := splitWords(`"a`); err == nil {
		t.Error("unclosed quote accepted")
	}
	if got := quoteAll([]string{"a", "it's", ""}); got != `a 'it'\''s' ''` {
		t.Error(got)
	}
}

func TestOverrides(t *testing.T) {
	o, rest := splitOverrides([]string{"sign=", "apk", "x=1"})
	if len(o) != 1 || len(rest) != 2 {
		t.Error(o, rest)
	}
}
