package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Recipe is one recipe of a task runner that a project offers.
type Recipe struct {
	// Source is the task runner: "just" or "make".
	Source string
	Name   string
	// Params is the parameter list in just syntax ("target=all +files"); empty for make and for no parameters.
	Params      string
	Description string
}

// The reasons a task runner gives no recipes although the project has its file.
const (
	// NoteMissing: the program is not on the search path.
	NoteMissing = "missing"
	// NoteUnreadable: the program failed or timed out reading the file.
	NoteUnreadable = "unreadable"
)

// Note says why the recipes of a task runner are not listed.
type Note struct {
	Source string
	Reason string
}

// Recipes are the recipes of a project and the notes about runners that could not be read.
type Recipes struct {
	Recipes []Recipe
	Notes   []Note
}

// justTimeout bounds the one call of just; it only parses, so a longer run means something is wrong.
const justTimeout = 10 * time.Second

// Recipes reads the recipes of the project from its justfile and Makefile. It starts no recipe: just only dumps
// the parsed file and make is not called at all, so nothing in the files is evaluated.
func (p Project) Recipes(ctx context.Context) Recipes {
	var r Recipes
	dir := p.Path
	if file := runnerFile(dir, "just"); file != "" {
		list, err := justRecipes(ctx, dir)
		if err != nil {
			reason := NoteUnreadable
			if errors.Is(err, exec.ErrNotFound) {
				reason = NoteMissing
			}
			r.Notes = append(r.Notes, Note{Source: "just", Reason: reason})
		}
		r.Recipes = append(r.Recipes, list...)
	}
	if file := runnerFile(dir, "make"); file != "" {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			r.Notes = append(r.Notes, Note{Source: "make", Reason: NoteUnreadable})
		}
		r.Recipes = append(r.Recipes, makeRecipes(string(b))...)
	}
	return r
}

type justDump struct {
	Recipes map[string]struct {
		Name       string  `json:"name"`
		Doc        *string `json:"doc"`
		Private    bool    `json:"private"`
		Parameters []struct {
			Name    string `json:"name"`
			Kind    string `json:"kind"`
			Default any    `json:"default"`
		} `json:"parameters"`
	} `json:"recipes"`
}

func justRecipes(ctx context.Context, dir string) ([]Recipe, error) {
	ctx, cancel := context.WithTimeout(ctx, justTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "just", "--dump", "--dump-format", "json")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	var dump justDump
	if err := json.Unmarshal(out.Bytes(), &dump); err != nil {
		return nil, err
	}
	var list []Recipe
	for name, r := range dump.Recipes {
		if r.Private || strings.HasPrefix(name, "_") {
			continue
		}
		var params []string
		for _, p := range r.Parameters {
			params = append(params, justParam(p.Name, p.Kind, p.Default))
		}
		rec := Recipe{Source: "just", Name: name, Params: strings.Join(params, " ")}
		if r.Doc != nil {
			rec.Description = *r.Doc
		}
		list = append(list, rec)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// justParam writes a parameter as in a justfile. shortcut: a default that is no plain string (an expression)
// shows as "…", as the dump has no source text; upgrade when someone needs the expression.
func justParam(name, kind string, def any) string {
	switch kind {
	case "plus":
		name = "+" + name
	case "star":
		name = "*" + name
	}
	switch d := def.(type) {
	case nil:
		return name
	case string:
		return name + "=" + d
	}
	return name + "=…"
}
