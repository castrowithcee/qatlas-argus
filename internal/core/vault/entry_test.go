package vault

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func TestDetailsAreChecked(t *testing.T) {
	good := forProjects(" mail ", "MAIL_TOKEN", "b", "a", "b")
	e := Entry{ID: newID(), Details: good}
	if err := check(nil, &e); err != nil {
		t.Fatal(err)
	}
	if e.Name != "mail" || !slices.Equal(e.Projects, []string{"a", "b"}) || !slices.Equal(good.Projects, []string{"b", "a", "b"}) {
		t.Fatalf("normalized to %+v from %+v", e.Details, good)
	}
	for name, d := range map[string]Details{
		"no name":           forAll(" ", "A"),
		"name on two lines": forAll("a\nb", "A"),
		"name like an ID":   forAll(newID(), "A"),
		"long name":         forAll(strings.Repeat("a", MaxNameLength+1), "A"),
		"long comment":      {Name: "a", Variable: "A", All: true, Comment: strings.Repeat("a", MaxCommentLength+1)},
		"no variable":       forAll("a", ""),
		"variable with =":   forAll("a", "A=B"),
		"variable of a run": forAll("a", "qargus_TMP"),
		"no project":        forProjects("a", "A"),
		"an empty project":  forProjects("a", "A", ""),
	} {
		if err := check(nil, &Entry{Details: d}); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, value := range map[string][]byte{"empty": nil, "null": []byte("not-a-real\x00"), "no text": {0xff},
		"too large": secret(strings.Repeat("a", MaxValueBytes))} {
		err := checkValue(value)
		if !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
		wantNoSecret(t, err)
	}
}

func TestAVariableIsUniquePerProject(t *testing.T) {
	entries := []Entry{{ID: "1", Details: forAll("shared", "TOKEN")}, {ID: "2", Details: forProjects("shop", "TOKEN", "p1", "p2")}}
	for name, c := range map[string]struct {
		e        Entry
		conflict string // the ID of the other entry
		project  string
	}{
		"another customer":        {Entry{ID: "3", Details: forProjects("c", "TOKEN", "p3")}, "", ""},
		"another variable":        {Entry{ID: "3", Details: forProjects("c", "OTHER", "p1")}, "", ""},
		"the same project":        {Entry{ID: "3", Details: forProjects("c", "TOKEN", "p2", "p3")}, "2", "p2"},
		"differs only by case":    {Entry{ID: "3", Details: forProjects("c", "token", "p1")}, "2", "p1"},
		"for all a second time":   {Entry{ID: "3", Details: forAll("c", "TOKEN")}, "1", ""},
		"the entry keeps its own": {Entry{ID: "2", Details: forProjects("shop", "TOKEN", "p1")}, "", ""},
	} {
		err := check(entries, &c.e)
		var conflict *ConflictError
		if c.conflict == "" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		} else if !errors.As(err, &conflict) || !errors.Is(err, core.ErrExists) || conflict.Other.ID != c.conflict || conflict.Project != c.project {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := check(entries, &Entry{ID: "3", Details: forAll("SHOP", "OTHER")}); !errors.Is(err, core.ErrExists) {
		t.Errorf("a name taken but for its case: %v", err)
	}
}

func TestAnEntryOfAProjectGoesBeforeOneForAll(t *testing.T) {
	entries := []Entry{{ID: "1", Details: forAll("shared", "TOKEN")}, {ID: "2", Details: forProjects("shop", "TOKEN", "p1")},
		{ID: "3", Details: forAll("mail", "MAIL")}}
	for project, want := range map[string][]string{"p1": {"2", "3"}, "p2": {"1", "3"}} {
		var got []string
		for _, e := range ForProject(entries, project) {
			got = append(got, e.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s gets %v, want %v", project, got, want)
		}
	}
}
