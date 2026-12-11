package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// areaProjects is the ID of the area Projects.
const areaProjects kit.AreaID = "projects"

// mainTab is the only tab of every area until the areas get views of their own.
const mainTab kit.TabID = "main"

// area is an area of the interface with the text its empty view shows.
type area struct {
	kit.Area
	empty kit.TextID
}

func areas() []area {
	one := func(id kit.AreaID, title, empty kit.TextID) area {
		return area{Area: kit.Area{ID: id, Title: title, Tabs: []kit.Tab{{ID: mainTab, Title: title}}}, empty: empty}
	}
	return []area{
		one(areaProjects, textAreaProjects, textEmptyProjects),
		one(areaTests, textAreaTests, textEmptyTests),
		one(areaCode, textAreaCode, textEmptyCode),
	}
}

func kitAreas(as []area) []kit.Area {
	out := make([]kit.Area, len(as))
	for i, a := range as {
		out[i] = a.Area
	}
	return out
}
