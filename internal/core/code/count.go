package code

import (
	"bufio"
	"bytes"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// binarySniff is how much of a file is searched for a NUL byte; the same window Git uses.
	binarySniff = 8000
	// maxLineBytes bounds the memory of one line; the rest of a longer line is counted but not looked at.
	maxLineBytes = 1 << 16
	// maxFileBlocks is how many of the longest comment blocks a file keeps.
	maxFileBlocks = 10
	// previewRunes is the length of the text shown for a comment block.
	previewRunes = 100
)

// Block is a run of consecutive lines that hold only comment.
type Block struct {
	// Path is the file of the block, relative to the project with "/".
	Path string
	// Start and End are the first and last line, counted from 1.
	Start, End int
	// Preview is the first line of the block, shortened. It is file content and not trustworthy.
	Preview string
}

// Lines is the length of the block.
func (b Block) Lines() int { return b.End - b.Start + 1 }

// File holds the numbers of one file.
type File struct {
	// Path is relative to the project with "/".
	Path string
	// Language is one of Languages, or Other for an unknown file.
	Language string
	// Lines is the total; Code, Comment and Blank add up to it for a language with detection. A line with code
	// and a trailing comment counts as code. Files without detection (text, JSON, other) count only Blank besides Lines.
	Lines, Code, Comment, Blank int
	// Blocks are the longest comment blocks, longest first.
	Blocks []Block
	// Test is true for a file that holds tests, by the naming patterns of its language.
	Test bool
	// Funcs are the functions of the file in source order, for the languages that have a finder. Empty for a
	// generated file and for one that could not be parsed.
	Funcs []Func
	// FuncErr is why a file of such a language has no functions, as a short text; empty if it has.
	FuncErr string
}

// Ratio is the share of comment lines in the lines that are no blank; it is false where no line has detection.
func (f File) Ratio() (float64, bool) {
	if f.Code+f.Comment == 0 {
		return 0, false
	}
	return float64(f.Comment) / float64(f.Code+f.Comment), true
}

// countFile reads r line by line and returns the numbers; ok is false for a binary file. LF and CRLF count
// alike.
func countFile(r io.Reader, rel string, syn *syntax) (f File, ok bool, err error) {
	br := bufio.NewReaderSize(r, 32<<10)
	head, _ := br.Peek(binarySniff)
	if bytes.IndexByte(head, 0) >= 0 {
		return File{}, false, nil
	}
	f = File{Path: rel, Language: Other}
	var sc *scanner
	if syn != nil {
		f.Language, f.Test = syn.name, syn.tests.match(rel)
		if !syn.plain {
			sc = &scanner{syn: syn}
		}
	}
	run := Block{Path: rel}
	endRun := func() {
		if run.Start != 0 {
			f.addBlock(run)
			run.Start, run.Preview = 0, ""
		}
	}
	for {
		text, ok, rerr := readLine(br)
		if !ok {
			endRun()
			return f, true, rerr
		}
		f.Lines++
		code, comment := false, false
		if sc != nil {
			code, comment = sc.line(text)
		}
		if strings.TrimSpace(text) == "" {
			f.Blank++
		}
		f.Code, f.Comment = f.Code+b2i(code), f.Comment+b2i(comment && !code)
		if comment && !code {
			if run.Start == 0 {
				run.Start = f.Lines
			}
			if run.Preview == "" {
				run.Preview = preview(text)
			}
			run.End = f.Lines
		} else {
			endRun()
		}
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// readLine returns the next line without its line end and with at most maxLineBytes of text. ok is false at
// the end of the input; a final line without a line end still counts.
func readLine(br *bufio.Reader) (text string, ok bool, err error) {
	var buf []byte
	seen := false
	for {
		chunk, err := br.ReadSlice('\n')
		seen = seen || len(chunk) > 0
		if room := maxLineBytes - len(buf); room > 0 {
			buf = append(buf, chunk[:min(room, len(chunk))]...)
		}
		switch err {
		case nil:
			return trimEnd(buf), true, nil
		case bufio.ErrBufferFull:
		case io.EOF:
			return trimEnd(buf), seen, nil
		default:
			return "", false, err
		}
	}
}

func trimEnd(b []byte) string {
	b = bytes.TrimSuffix(b, []byte("\n"))
	return string(bytes.TrimSuffix(b, []byte("\r")))
}

// preview makes the text of a comment line short and valid UTF-8 without the comment marks in front of it, so
// a line of marks only gives nothing. Control characters stay, for the screen to handle.
func preview(line string) string {
	line = strings.ToValidUTF8(strings.TrimLeft(strings.TrimSpace(line), "/*#\"' \t"), "\uFFFD")
	if utf8.RuneCountInString(line) <= previewRunes {
		return line
	}
	return string([]rune(line)[:previewRunes]) + "…"
}

// addBlock keeps the longest blocks, longest first, earlier first among equals.
func (f *File) addBlock(b Block) {
	f.Blocks = append(f.Blocks, b)
	sort.SliceStable(f.Blocks, func(i, j int) bool { return f.Blocks[i].Lines() > f.Blocks[j].Lines() })
	if len(f.Blocks) > maxFileBlocks {
		f.Blocks = f.Blocks[:maxFileBlocks]
	}
}
