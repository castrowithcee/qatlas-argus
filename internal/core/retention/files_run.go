package retention

import "context"

// removeRunFiles removes the folder of the files of a run; it goes with the log of the run.
func (j *job) removeRunFiles(id string) {
	if j.s.HasRunFiles(id) {
		j.remove(KindFiles, j.s.RunFilesDir(id))
	}
}

// runFiles removes what lies among the folders of the runs and belongs to none, of this machine or of a host. A run
// has its row before its folder is made, so the folder of a run that waits or runs is never taken.
func (j *job) runFiles(ctx context.Context) error {
	for _, name := range j.s.RunFileEntries() {
		var n int
		if err := j.s.SQL().QueryRowContext(ctx, `SELECT (SELECT count(*) FROM runs WHERE id = ?)
			+ (SELECT count(*) FROM host_runs WHERE id = ?)`, name, name).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			j.remove(KindFiles, j.s.RunFilesDir(name))
		}
	}
	return nil
}
