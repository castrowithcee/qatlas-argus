package tui

import "github.com/castrowithcee/qatlas-kit/uiprefs"

// prefsFormatKey and prefsFormat mark a settings file written since the start page became a choice.
const (
	prefsFormatKey = "format"
	prefsFormat    = 2
)

// prefsSchema is the schema of the settings file of the device.
func prefsSchema(themes, areas []string) uiprefs.Schema {
	return uiprefs.Schema{Themes: themes, Areas: areas, DefaultArea: areas[0], ReleaseCheck: true,
		Rewrite: dropUnchosenStart, WriteKeys: map[string]any{prefsFormatKey: prefsFormat}}
}

// dropUnchosenStart treats the start page of a file without the format mark as not set. Earlier versions
// wrote it with every change of theme or language, so it was never a choice. A version that does not know the
// mark and saves the file again drops it, which makes the start page count as not set again.
func dropUnchosenStart(raw map[string]any) {
	if _, marked := raw[prefsFormatKey]; !marked {
		delete(raw, "start")
	}
}
