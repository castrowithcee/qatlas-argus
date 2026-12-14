package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Code.
const (
	textKeySort        kit.TextID = "argus.key.sort"
	textHintSort       kit.TextID = "argus.hint.sort"
	textEmptyCodeFiles kit.TextID = "argus.empty.codefiles"
	textColFile        kit.TextID = "argus.col.file"
	textColTest        kit.TextID = "argus.col.test"
	textCodeTestFile   kit.TextID = "argus.code.testfile"
	textColLines       kit.TextID = "argus.col.lines"
	textColCode        kit.TextID = "argus.col.code"
	textColComment     kit.TextID = "argus.col.comment"
	textColBlank       kit.TextID = "argus.col.blank"
	textColShare       kit.TextID = "argus.col.share"
	textCodeProject    kit.TextID = "argus.code.project"
	textCodeTotals     kit.TextID = "argus.code.totals"
	textCodeSorted     kit.TextID = "argus.code.sorted"
	textCodeFile       kit.TextID = "argus.code.file"
	textCodeCounts     kit.TextID = "argus.code.counts"
	textCodeLongest    kit.TextID = "argus.code.longest"
	textCodeNoComments kit.TextID = "argus.code.nocomments"
	textCodeBlock      kit.TextID = "argus.code.block"
	textCodeError      kit.TextID = "argus.code.error"
	textCodeFuncHead   kit.TextID = "argus.code.funchead"
	textCodeFuncNone   kit.TextID = "argus.code.funcnone"
	textCodeFuncs      kit.TextID = "argus.code.funcs"
	textCodeFunc       kit.TextID = "argus.code.func"
	textCodeFuncErr    kit.TextID = "argus.code.funcerr"
	textLangOther      kit.TextID = "argus.code.langother"
	textSortPath       kit.TextID = "argus.sort.path"
	textSortLines      kit.TextID = "argus.sort.lines"
	textSortCode       kit.TextID = "argus.sort.code"
	textSortComment    kit.TextID = "argus.sort.comment"
	textSortBlank      kit.TextID = "argus.sort.blank"
	textSortRatio      kit.TextID = "argus.sort.ratio"
)

// The texts of the history view of the area Code.
const (
	textKeyHistory     kit.TextID = "argus.key.history"
	textHintHistory    kit.TextID = "argus.hint.history"
	textKeyMark        kit.TextID = "argus.key.mark"
	textHintMark       kit.TextID = "argus.hint.mark"
	textEmptyHistory   kit.TextID = "argus.empty.history"
	textColCommit      kit.TextID = "argus.col.commit"
	textColDate        kit.TextID = "argus.col.date"
	textColSubject     kit.TextID = "argus.col.subject"
	textHistoryCount   kit.TextID = "argus.history.count"
	textHistoryBase    kit.TextID = "argus.history.base"
	textHistoryAuto    kit.TextID = "argus.history.auto"
	textHistoryNothing kit.TextID = "argus.history.nothing"
	textHistoryCompare kit.TextID = "argus.history.compare"
	textHistoryDelta   kit.TextID = "argus.history.delta"
	textHistoryChange  kit.TextID = "argus.history.change"
	textStatusNew      kit.TextID = "argus.status.new"
	textStatusRemoved  kit.TextID = "argus.status.removed"
	textStatusChanged  kit.TextID = "argus.status.changed"
)

// historyTexts are the texts of the history view in one language.
func historyTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyHistory:     "Dateien und Verlauf wechseln",
			textHintHistory:    "Verlauf",
			textKeyMark:        "Vergleichsstand markieren",
			textHintMark:       "Vergleichsstand",
			textEmptyHistory:   "Noch keine Commits aufgezeichnet.\nZeichne mit `qargus code record <Projekt>` auf.",
			textColCommit:      "Commit",
			textColDate:        "Datum",
			textColSubject:     "Betreff",
			textHistoryCount:   "Verlauf:   %d Commits aufgezeichnet",
			textHistoryBase:    "Vergleich: mit %s ({history} zeigt die Dateien)",
			textHistoryAuto:    "dem vorherigen Commit",
			textHistoryNothing: "Commit %s: kein älterer Commit zum Vergleichen.",
			textHistoryCompare: "Vergleich: %s bis %s, %d Dateien geändert",
			textHistoryDelta:   "Summe:     Zeilen %+d, Code %+d, Kommentar %+d, leer %+d",
			textHistoryChange:  "  %s %s: Zeilen %+d, Code %+d, Komm. %+d",
			textStatusNew:      "neu",
			textStatusRemoved:  "entfernt",
			textStatusChanged:  "geändert",
		}
	}
	return map[kit.TextID]string{
		textKeyHistory:     "switch between files and history",
		textHintHistory:    "history",
		textKeyMark:        "mark the commit to compare with",
		textHintMark:       "compare base",
		textEmptyHistory:   "No commits recorded yet.\nRecord with `qargus code record <project>`.",
		textColCommit:      "Commit",
		textColDate:        "Date",
		textColSubject:     "Subject",
		textHistoryCount:   "History:  %d commits recorded",
		textHistoryBase:    "Compare:  with %s ({history} shows the files)",
		textHistoryAuto:    "the previous commit",
		textHistoryNothing: "Commit %s: no older commit to compare with.",
		textHistoryCompare: "Compare:  %s to %s, %d files changed",
		textHistoryDelta:   "Total:    lines %+d, code %+d, comment %+d, blank %+d",
		textHistoryChange:  "  %s %s: lines %+d, code %+d, comm. %+d",
		textStatusNew:      "new",
		textStatusRemoved:  "removed",
		textStatusChanged:  "changed",
	}
}

// sortTexts names the sort keys of the core.
var sortTexts = map[string]kit.TextID{"path": textSortPath, "lines": textSortLines, "code": textSortCode,
	"comment": textSortComment, "blank": textSortBlank, "ratio": textSortRatio}

// testFileTexts are the texts that mark test files in the area Code.
func testFileTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{textColTest: "Test", textCodeTestFile: "Testdatei"}
	}
	return map[kit.TextID]string{textColTest: "Test", textCodeTestFile: "test file"}
}

// codeTexts are the texts of the area Code in one language.
func codeTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeySort:        "Sortierung wechseln",
			textHintSort:       "sortieren",
			textEmptyCodeFiles: "Keine Dateien gefunden.",
			textColFile:        "Datei",
			textColLines:       "Zeilen",
			textColCode:        "Code",
			textColComment:     "Komm.",
			textColBlank:       "Leer",
			textColShare:       "Komm. %",
			textCodeProject:    "Projekt:   %s",
			textCodeTotals:     "Summe:     %d Dateien, %d Zeilen, %d Code, %d Komm., %d leer, Anteil %s",
			textCodeSorted:     "Sortiert:  nach %s",
			textCodeFile:       "Datei:     %s (%s)",
			textCodeCounts:     "Zeilen:    %d (Code %d, Kommentar %d, leer %d)",
			textCodeLongest:    "Längste Kommentare:",
			textCodeNoComments: "Keine Kommentare.",
			textCodeBlock:      "  Zeilen %d-%d (%d): %s",
			textCodeError:      "Das Projekt ist nicht lesbar: %s",
			textLangOther:      "ohne Kommentarerkennung",
			textSortPath:       "Pfad",
			textSortLines:      "Zeilen",
			textSortCode:       "Code",
			textSortComment:    "Kommentaren",
			textSortBlank:      "Leerzeilen",
			textSortRatio:      "Kommentaranteil",
		}
	}
	return map[kit.TextID]string{
		textKeySort:        "change sort order",
		textHintSort:       "sort",
		textEmptyCodeFiles: "No files found.",
		textColFile:        "File",
		textColLines:       "Lines",
		textColCode:        "Code",
		textColComment:     "Comm.",
		textColBlank:       "Blank",
		textColShare:       "Comm. %",
		textCodeProject:    "Project:  %s",
		textCodeTotals:     "Total:    %d files, %d lines, %d code, %d comment, %d blank, comment share %s",
		textCodeSorted:     "Sorted:   by %s",
		textCodeFile:       "File:     %s (%s)",
		textCodeCounts:     "Lines:    %d (code %d, comment %d, blank %d)",
		textCodeLongest:    "Longest comments:",
		textCodeNoComments: "No comments.",
		textCodeBlock:      "  lines %d-%d (%d): %s",
		textCodeError:      "The project cannot be read: %s",
		textLangOther:      "no comment detection",
		textSortPath:       "path",
		textSortLines:      "lines",
		textSortCode:       "code",
		textSortComment:    "comments",
		textSortBlank:      "blank lines",
		textSortRatio:      "comment share",
	}
}

// funcTexts are the texts of the functions in the area Code in one language.
func funcTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textCodeFuncHead: "Funktion: %s (%d Zeilen, Komplexität %d)",
			textCodeFuncNone: "Funktion: keine gefunden",
			textCodeFuncs:    "Längste Funktionen:",
			textCodeFunc:     "  %s: Zeilen %d-%d (%d), Komplexität %d",
			textCodeFuncErr:  "Funktionen nicht gemessen: %s",
		}
	}
	return map[kit.TextID]string{
		textCodeFuncHead: "Function: %s (%d lines, complexity %d)",
		textCodeFuncNone: "Function: none found",
		textCodeFuncs:    "Longest functions:",
		textCodeFunc:     "  %s: lines %d-%d (%d), complexity %d",
		textCodeFuncErr:  "Functions not measured: %s",
	}
}
