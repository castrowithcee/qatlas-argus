package runs

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The names of the files of a run on a host are data of another machine. They are held to what every system can
// write, on each system, so a fetch behaves the same everywhere.

// maxNameBytes bounds a whole name, maxPartBytes one part of it.
const (
	maxNameBytes = 1024
	maxPartBytes = 255
)

// SafeName reports whether name, a path with "/", can be written below a folder on Linux, macOS and Windows.
func SafeName(name string) bool {
	if name == "" || len(name) > maxNameBytes || !utf8.ValidString(name) || strings.ContainsAny(name, `\:<>"|?*`) ||
		strings.ContainsFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError }) {
		return false
	}
	for _, p := range strings.Split(name, "/") {
		// The dot and the space at the end also cover "." and "..".
		if p == "" || len(p) > maxPartBytes || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || reservedOnWindows(p) {
			return false
		}
	}
	return true
}

// reservedOnWindows reports whether the part is a device of Windows, which it is also with an extension.
func reservedOnWindows(part string) bool {
	base, _, _ := strings.Cut(part, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	n, ok := strings.CutPrefix(base, "COM")
	if !ok {
		n, ok = strings.CutPrefix(base, "LPT")
	}
	return ok && utf8.RuneCountInString(n) == 1 && strings.ContainsAny(n, "0123456789¹²³")
}

func isASCII(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r >= utf8.RuneSelf })
}

// fold maps a name to what a system that ignores case takes as the same.
func fold(s string) string {
	return strings.Map(func(r rune) rune {
		low := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			low = min(low, f)
		}
		return low
	}, s)
}

func splitPath(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '/' })
}

// choose returns the listed files to have in the folder, the smallest first, and notes the others in out. local are
// the files the folder has, which count against the limit unless they are among those listed.
func choose(listed []HostFile, local []core.RunFile, out *FilesFetched) []HostFile {
	return withinLimit(writable(listed, out), local, out)
}

// writable are the files whose names can be written and do not clash, taken in the order of the names.
func writable(listed []HostFile, out *FilesFetched) []HostFile {
	sorted := slices.Clone(listed)
	slices.SortFunc(sorted, func(a, b HostFile) int { return cmp.Compare(a.Name, b.Name) })
	seen := names{files: map[string]bool{}, dirs: map[string]string{}}
	var ok []HostFile
	for _, f := range sorted {
		switch {
		case f.Bytes < 0 || !SafeName(f.Name):
			out.Omit(OmitUnsafeName, 1, max(f.Bytes, 0))
		case !seen.add(f.Name):
			out.Omit(OmitCollision, 1, f.Bytes)
		default:
			ok = append(ok, f)
		}
	}
	return ok
}

// names are the files and directories taken so far, by their folded form; dirs keeps how each was written.
type names struct {
	files map[string]bool
	dirs  map[string]string
}

// add takes name unless it clashes with a name taken before.
func (n names) add(name string) bool {
	parts := splitPath(name)
	if key := fold(name); n.files[key] || n.dirs[key] != "" {
		return false
	}
	for i := 1; i < len(parts); i++ {
		prefix := strings.Join(parts[:i], "/")
		if k := fold(prefix); n.files[k] || n.dirs[k] != "" && n.dirs[k] != prefix {
			return false
		}
	}
	n.files[fold(name)] = true
	for i := 1; i < len(parts); i++ {
		prefix := strings.Join(parts[:i], "/")
		n.dirs[fold(prefix)] = prefix
	}
	return true
}

// withinLimit keeps the smallest files that fit within the limit, so the largest are left out first.
func withinLimit(files []HostFile, local []core.RunFile, out *FilesFetched) []HostFile {
	slices.SortStableFunc(files, func(a, b HostFile) int { return cmp.Compare(a.Bytes, b.Bytes) })
	named := map[string]bool{}
	for _, f := range files {
		named[f.Name] = true
	}
	left := out.Limit
	for _, f := range local {
		if !named[filepath.ToSlash(f.Name)] {
			left -= f.Bytes
		}
	}
	n := 0
	for ; n < len(files) && files[n].Bytes <= left; n++ {
		left -= files[n].Bytes
	}
	for _, f := range files[n:] {
		out.Omit(OmitTooLarge, 1, f.Bytes)
	}
	return files[:n]
}
