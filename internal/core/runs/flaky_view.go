package runs

import "github.com/castrowithcee/qatlas-kit/output"

// FlakyColumns are the columns of the list of flaky tests.
var FlakyColumns = []string{"project", "recipe", "runner", "suite", "name", "count", "last", "failed_run", "passed_run"}

// WholeRecipe stands in a table for the name of a flaky test that is the recipe as a whole.
const WholeRecipe = "(whole recipe)"

// FlakyList is the list of flaky tests as FlakyTests returns it. A recipe that is flaky as a whole has a null
// suite and name, and short, for tables, names it WholeRecipe.
func FlakyList(list []Flaky, short bool) output.Collection {
	rows := make([]output.Row, len(list))
	for i, f := range list {
		var suite, name any
		if f.Test != nil {
			suite, name = f.Test.Suite, f.Test.Name
		} else if short {
			name = WholeRecipe
		}
		rows[i] = output.Row{"project": f.Project, "recipe": f.Recipe, "runner": f.Runner, "suite": suite, "name": name,
			"count": int64(f.Count), "last": shown(f.Last), "failed_run": f.Failed.ID, "passed_run": f.Passed}
	}
	return output.Collection{Columns: FlakyColumns, Rows: rows}
}

// RepeatFields name the run this one repeats and the run that repeated it, with its state; they are empty for a
// run without either.
func RepeatFields(r Run) []output.Field {
	return []output.Field{{Name: "repeat_of", Value: r.RepeatOf}, {Name: "repeat", Value: r.Repeat},
		{Name: "repeat_state", Value: string(r.RepeatState)}}
}
