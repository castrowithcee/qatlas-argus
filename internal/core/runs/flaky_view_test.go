package runs

import (
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

func TestFlakyListNamesTheWholeRecipeOnlyInTables(t *testing.T) {
	list := []Flaky{{Recipe: "check"}, {Recipe: "check", Test: &results.Failure{Suite: "s", Name: "n"}}}
	if got := FlakyList(list, false).Rows[0]["name"]; got != nil {
		t.Errorf("JSON name %v, want null", got)
	}
	if got := FlakyList(list, true).Rows; got[0]["name"] != WholeRecipe || got[1]["name"] != "n" {
		t.Errorf("table rows %v", got)
	}
}
