package tui

import (
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// iconSet holds the glyphs of one value of the icons setting. The frame itself leaves them out in a terminal that
// does not draw UTF-8, so the setting never has to look at the character set.
type iconSet struct {
	logo  string
	areas map[kit.AreaID]string
}

var (
	unicodeIcons = iconSet{logo: "◆", areas: map[kit.AreaID]string{
		areaOverview: "▣", areaProjects: "▦", areaTests: "◈", areaCode: "▤", areaHosts: "◎", areaSettings: "⚙",
	}}
	// The nerd font glyphs are Font Awesome code points of the patched fonts.
	nerdFontIcons = iconSet{logo: "", areas: map[kit.AreaID]string{
		areaOverview: "\uf0e4", areaProjects: "", areaTests: "", areaCode: "", areaHosts: "", areaSettings: "",
	}}
)

// iconsFor returns the glyphs of a value of the setting; only none gives no icons.
func iconsFor(value string) iconSet {
	switch value {
	case uiprefs.IconsNerdFont:
		return nerdFontIcons
	case uiprefs.IconsNone:
		return iconSet{}
	}
	return unicodeIcons
}

// iconAreas are the areas for the frame, each with the glyph of the icons setting.
func iconAreas(as []area, icons string) []kit.Area {
	set := iconsFor(icons)
	out := kitAreas(as)
	for i := range out {
		out[i].Icon = set.areas[out[i].ID]
	}
	return out
}
