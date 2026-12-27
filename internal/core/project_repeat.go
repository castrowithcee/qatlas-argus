package core

import "context"

// SettingRepeatFailed is the setting that repeats a failed run on a commit, as a SettingError names it.
const SettingRepeatFailed = "repeat_failed"

// SetRepeatFailed sets whether a failed run on a commit is repeated once. The repeat never changes the result of
// the failed run, it only shows whether the failure is flaky.
func (s *Store) SetRepeatFailed(ctx context.Context, name string, on bool) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setRepeatFailed(ctx, tx, on) })
}

func (p *Project) setRepeatFailed(ctx context.Context, tx Tx, on bool) error {
	p.RepeatFailed = on
	_, err := tx.ExecContext(ctx, `UPDATE projects SET repeat_failed = ? WHERE id = ?`, on, p.ID)
	return err
}
