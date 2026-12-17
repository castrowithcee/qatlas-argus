package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// cleanupHelp is the part of the help of `project set` about --cleanup-recipe.
const cleanupHelp = "--cleanup-recipe sets a recipe of the project that qargus runs after every run of it, whatever its end:\n" +
	"passed, failed, cancelled or timed out. It runs with the same environment as the run, so QARGUS_RUN_SLUG\n" +
	"names the run and the recipe finds what this run left behind, for instance in the justfile or Makefile of\n" +
	"the project:\n\n" +
	"    docker compose -p \"${QARGUS_RUN_SLUG:-myproject}\" down -v\n\n" +
	"It has its own time limit. If it fails or runs into it, the run keeps its state and exit code and gets a\n" +
	"notice. For a run that was lost, qargus runs it at the next run of the project and when the service starts.\n" +
	"An empty name (--cleanup-recipe \"\") removes it.\n\n"

// cleanupFlag is the option of `project set` for the recipe that runs after every run.
type cleanupFlag struct{ recipe string }

func (c *cleanupFlag) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&c.recipe, "cleanup-recipe", "", "recipe that runs after every run, whatever its end (empty removes it)")
}

func (c *cleanupFlag) step(ctx context.Context, name string, cmd *cobra.Command) setStep {
	return setStep{cmd.Flags().Changed("cleanup-recipe"), func(s *core.Store) (core.Project, error) { return s.SetCleanupRecipe(ctx, name, c.recipe) },
		func(p core.Project) []output.Field {
			return []output.Field{{Name: "cleanup_recipe", Value: p.CleanupRecipe}}
		}}
}
