package vault

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The limits of the vault. All entries together fit into the state a vault process takes (vaultproc.MaxState).
const (
	MaxEntries       = 200
	MaxValueBytes    = 16 << 10
	MaxNameLength    = 100
	MaxCommentLength = 500
)

// ownPrefix starts the variables a run sets itself, which no entry may replace.
const ownPrefix = "QARGUS_"

var (
	variablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	idPattern       = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
)

// Details are what a person sets on an entry besides its value. None of it is secret.
type Details struct {
	Name    string `json:"name"`
	Comment string `json:"comment,omitempty"`
	// Variable is the environment variable that carries the value.
	Variable string `json:"variable"`
	// All assigns the entry to every project, also later ones. Otherwise Projects holds the IDs of its projects.
	All      bool     `json:"all_projects"`
	Projects []string `json:"projects,omitempty"`
}

// Entry is one entry of the vault without its value. The ID is random and stays for good.
type Entry struct {
	ID string `json:"id"`
	Details
}

// appliesTo reports whether the entry is assigned to the project itself or to all.
func (e Entry) appliesTo(project string) bool { return e.All || slices.Contains(e.Projects, project) }

// ConflictError reports a variable that would have two values in one project.
type ConflictError struct {
	Variable string
	// Project is the ID of the project; empty means that both entries are for all projects.
	Project string
	// Other is the entry that has the variable already.
	Other Entry
}

func (e *ConflictError) Error() string {
	whom := "all projects"
	if e.Project != "" {
		whom = "one of the projects"
	}
	return fmt.Sprintf("the entry %q already sets %s for %s", e.Other.Name, e.Variable, whom)
}

func (e *ConflictError) Unwrap() error { return core.ErrExists }

// ForProject returns the entries that apply to the project: its own, and those for all projects whose variable no own
// entry sets.
func ForProject(entries []Entry, project string) []Entry {
	var out []Entry
	for _, e := range entries {
		if !e.appliesTo(project) {
			continue
		}
		replaced := e.All && slices.ContainsFunc(entries, func(o Entry) bool {
			return !o.All && o.appliesTo(project) && strings.EqualFold(o.Variable, e.Variable)
		})
		if !replaced {
			out = append(out, e)
		}
	}
	return out
}

func newID() string {
	var id [16]byte
	_, _ = rand.Read(id[:]) // never fails
	return hex.EncodeToString(id[:])
}

// find returns the index of the entry with the ID ref, else of the one with that name, else -1.
func find(entries []Entry, ref string) int {
	if i := slices.IndexFunc(entries, func(e Entry) bool { return strings.EqualFold(e.ID, ref) }); i >= 0 {
		return i
	}
	return slices.IndexFunc(entries, func(e Entry) bool { return strings.EqualFold(e.Name, ref) })
}

// check brings the details of e into their stored form and refuses what is invalid or taken by another entry. Names
// and variables differ only by more than case, because Windows ignores the case of a variable.
func check(entries []Entry, e *Entry) error {
	if err := e.Details.normalize(); err != nil {
		return err
	}
	for _, o := range entries {
		if o.ID == e.ID {
			continue
		}
		if strings.EqualFold(o.Name, e.Name) {
			return fmt.Errorf("%w: an entry named %q", core.ErrExists, o.Name)
		}
		if !strings.EqualFold(o.Variable, e.Variable) || o.All != e.All {
			continue
		}
		if e.All {
			return &ConflictError{Variable: e.Variable, Other: o}
		}
		for _, p := range e.Projects {
			if slices.Contains(o.Projects, p) {
				return &ConflictError{Variable: e.Variable, Project: p, Other: o}
			}
		}
	}
	return nil
}

func (d *Details) normalize() error {
	d.Name, d.Comment = strings.TrimSpace(d.Name), strings.TrimSpace(d.Comment)
	switch {
	case d.Name == "" || !line(d.Name, MaxNameLength):
		return invalid("the name needs 1 to %d characters on one line", MaxNameLength)
	case idPattern.MatchString(d.Name):
		return invalid("the name looks like the ID of an entry")
	case !line(d.Comment, MaxCommentLength):
		return invalid("the comment may have at most %d characters on one line", MaxCommentLength)
	case !variablePattern.MatchString(d.Variable) || len(d.Variable) > MaxNameLength:
		return invalid("the variable needs letters, digits and _ and starts with no digit, with at most %d characters",
			MaxNameLength)
	case strings.HasPrefix(strings.ToUpper(d.Variable), ownPrefix):
		return invalid("variables that start with %s belong to qargus", ownPrefix)
	}
	if d.All {
		d.Projects = nil
		return nil
	}
	projects := slices.Clone(d.Projects)
	slices.Sort(projects)
	d.Projects = slices.Compact(projects)
	if len(d.Projects) == 0 || d.Projects[0] == "" {
		return invalid("name at least one project, or all projects")
	}
	return nil
}

// line reports whether text is valid, has no control characters and at most limit characters.
func line(text string, limit int) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit && strings.IndexFunc(text, unicode.IsControl) < 0
}

// checkValue refuses a value no environment variable can carry on every system. The error never quotes it.
func checkValue(value []byte) error {
	switch {
	case len(value) == 0:
		return invalid("the value is empty")
	case len(value) > MaxValueBytes:
		return invalid("the value has more than %d bytes", MaxValueBytes)
	case !utf8.Valid(value) || slices.Contains(value, 0):
		return invalid("the value must be text without null characters")
	}
	return nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{core.ErrInvalid}, args...)...)
}
