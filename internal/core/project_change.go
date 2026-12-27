package core

import (
	"context"
	"fmt"
)

// The settings of a project as a SettingError names them, the names `project show` gives them.
const (
	SettingJUnit              = "junit"
	SettingRemote             = "remote"
	SettingStatusCommand      = "status_command"
	SettingStatusQueued       = "status_queued"
	SettingCleanupRecipe      = "cleanup_recipe"
	SettingWatchBranches      = "watch_branches"
	SettingWatchTags          = "watch_tags"
	SettingWatchRecipe        = "watch_recipe"
	SettingWatchTarget        = "watch_target"
	SettingWatchInterval      = "watch_interval"
	SettingWatchCancelRunning = "watch_cancel_running"
	SettingGitAccess          = "git_access"
)

// SettingError is the refusal of one setting; its text is that of Err.
type SettingError struct {
	Setting string
	// Rule is the index of the rule for automatic runs the setting belongs to; 0 for every other setting.
	Rule int
	Err  error
}

func (e *SettingError) Error() string { return e.Err.Error() }
func (e *SettingError) Unwrap() error { return e.Err }

// refuse names the setting err is about; nil stays nil.
func refuse(setting string, err error) error {
	if err == nil {
		return nil
	}
	return &SettingError{Setting: setting, Err: err}
}

// ProjectChange names settings to change together; a nil field stays as it is.
type ProjectChange struct {
	JUnit, Remote, StatusCommand *string
	StatusQueued                 *bool
	Ports                        *int
	CleanupRecipe                *string
	RepeatFailed                 *bool
	// GitAccess is the ID or name of the Git access to assign; empty takes the assignment off.
	GitAccess *string
	Watch     WatchChange
	Offload   OffloadChange
}

// ChangeProject makes all changes of c to the project with the ID, and those of also, in one transaction: a
// value that is refused, with a SettingError, leaves every setting as it was. Settings c does not name are not
// written, so the noted refs of a watched project stay unless a pattern is named.
func (s *Store) ChangeProject(ctx context.Context, id string, c ProjectChange, also func(Tx) error) error {
	return s.Write(ctx, func(tx Tx) error {
		all, err := queryProjects(ctx, tx)
		if err != nil {
			return err
		}
		for _, p := range all {
			if p.ID != id {
				continue
			}
			if err := p.change(ctx, tx, c); err != nil {
				return err
			}
			return also(tx)
		}
		return fmt.Errorf("%w: the project was removed", ErrNotFound)
	})
}

func (p *Project) change(ctx context.Context, tx Tx, c ProjectChange) error {
	for _, set := range []struct {
		value *string
		write func(context.Context, Tx, string) error
	}{{c.JUnit, p.setJUnit}, {c.Remote, p.setRemote}, {c.StatusCommand, p.setStatusCommand},
		{c.GitAccess, p.setGitAccess}} {
		if set.value == nil {
			continue
		}
		if err := set.write(ctx, tx, *set.value); err != nil {
			return err
		}
	}
	for _, set := range []struct {
		value *bool
		write func(context.Context, Tx, bool) error
	}{{c.StatusQueued, p.setStatusQueued}, {c.RepeatFailed, p.setRepeatFailed}} {
		if set.value == nil {
			continue
		}
		if err := set.write(ctx, tx, *set.value); err != nil {
			return err
		}
	}
	if c.Ports != nil {
		if err := p.setPorts(ctx, tx, *c.Ports); err != nil {
			return err
		}
	}
	if c.CleanupRecipe != nil {
		if err := p.setCleanupRecipe(ctx, tx, *c.CleanupRecipe); err != nil {
			return err
		}
	}
	if c.Offload != (OffloadChange{}) {
		if err := p.setOffload(ctx, tx, c.Offload); err != nil {
			return err
		}
	}
	if c.Watch == (WatchChange{}) {
		return nil
	}
	return p.setWatch(ctx, tx, c.Watch)
}

// changeNamed runs change on the project with the name and returns the project as change left it.
func (s *Store) changeNamed(ctx context.Context, name string, change func(Tx, *Project) error) (Project, error) {
	var p Project
	err := s.Write(ctx, func(tx Tx) error {
		var err error
		if p, err = findProject(ctx, tx, name); err != nil {
			return err
		}
		return change(tx, &p)
	})
	if err != nil {
		return Project{}, err
	}
	return p, nil
}
