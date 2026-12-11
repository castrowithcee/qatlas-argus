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
	textLangOther      kit.TextID = "argus.code.langother"
	textSortPath       kit.TextID = "argus.sort.path"
	textSortLines      kit.TextID = "argus.sort.lines"
	textSortCode       kit.TextID = "argus.sort.code"
	textSortComment    kit.TextID = "argus.sort.comment"
	textSortBlank      kit.TextID = "argus.sort.blank"
	textSortRatio      kit.TextID = "argus.sort.ratio"
)

// sortTexts names the sort keys of the core.
var sortTexts = map[string]kit.TextID{"path": textSortPath, "lines": textSortLines, "code": textSortCode,
	"comment": textSortComment, "blank": textSortBlank, "ratio": textSortRatio}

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
