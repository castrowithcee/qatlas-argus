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

func one(id kit.AreaID, title, empty kit.TextID) area {
	return area{Area: kit.Area{ID: id, Title: title, Tabs: []kit.Tab{{ID: mainTab, Title: title}}}, empty: empty}
}

func areas() []area {
	return []area{
		one(areaProjects, textAreaProjects, textEmptyProjects),
		one(areaTests, textAreaTests, textEmptyTests),
		one(areaCode, textAreaCode, textEmptyCode),
	}
}

// syncAreas shows the area Hosts once a host is registered, and while it is open. Without hosts the interface
// has the areas it always had; the key for hosts opens the area.
func (m *model) syncAreas() {
	m.areas = areas()
	if len(m.hosts.hosts) > 0 || m.area == areaHosts {
		m.areas = append(m.areas, one(areaHosts, textAreaHosts, textEmptyHosts))
	}
}

func kitAreas(as []area) []kit.Area {
	out := make([]kit.Area, len(as))
	for i, a := range as {
		out[i] = a.Area
	}
	return out
}
