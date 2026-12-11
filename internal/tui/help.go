package tui

import (
	"embed"
	"io/fs"
)

//go:embed help
var helpFiles embed.FS

// helpPages is the Markdown help of the interface, one folder per topic.
func helpPages() fs.FS {
	pages, err := fs.Sub(helpFiles, "help")
	if err != nil {
		panic(err) // the folder is embedded above, so it exists
	}
	return pages
}
