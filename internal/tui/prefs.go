package tui

import "github.com/castrowithcee/qatlas-kit/uiprefs"

// prefsFormatKey and prefsFormat mark a settings file written since the start page became a choice.
const (
	prefsFormatKey = "format"
	prefsFormat    = 2
)

// tooltipsKey switches the tooltips; uiprefs has no setting for them.
const tooltipsKey = "tooltips"

// prefsSchema is the schema of the settings file of the device. Loading puts into tooltips what the file says about
// them, on where it says nothing; a save writes what WriteKeys holds then.
func prefsSchema(themes, areas []string, tooltips *bool) uiprefs.Schema {
	*tooltips = true
	return uiprefs.Schema{Themes: themes, Areas: areas, DefaultArea: areas[0], ReleaseCheck: true, RightClick: true,
		Rewrite: func(raw map[string]any) {
			dropUnchosenStart(raw)
			if on, ok := raw[tooltipsKey].(bool); ok {
				*tooltips = on
			}
		},
		WriteKeys: map[string]any{prefsFormatKey: prefsFormat, tooltipsKey: true}}
}

// dropUnchosenStart treats the start page of a file without the format mark as not set. Earlier versions
// wrote it with every change of theme or language, so it was never a choice. A version that does not know the
// mark and saves the file again drops it, which makes the start page count as not set again.
func dropUnchosenStart(raw map[string]any) {
	if _, marked := raw[prefsFormatKey]; !marked {
		delete(raw, "start")
	}
}
