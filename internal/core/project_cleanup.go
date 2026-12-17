package core

import (
	"context"
	"fmt"
	"strings"
)

// SetCleanupRecipe sets the recipe the project runs after each of its runs; an empty name clears it. The
// recipe must be one the project has now.
func (s *Store) SetCleanupRecipe(ctx context.Context, name, recipe string) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setCleanupRecipe(ctx, tx, recipe) })
}

func (p *Project) setCleanupRecipe(ctx context.Context, tx Tx, recipe string) error {
	recipe = strings.TrimSpace(recipe)
	if recipe != "" {
		if err := checkWatchRecipe(recipe); err != nil {
			return refuse(SettingCleanupRecipe, err)
		}
		found := false
		for _, r := range p.Recipes(ctx).Recipes {
			found = found || r.Name == recipe
		}
		if !found {
			return refuse(SettingCleanupRecipe, fmt.Errorf("%w: the project %q has no recipe %q", ErrInvalid, p.Name, recipe))
		}
	}
	p.CleanupRecipe = recipe
	_, err := tx.ExecContext(ctx, `UPDATE projects SET cleanup_recipe = ? WHERE id = ?`, recipe, p.ID)
	return err
}
