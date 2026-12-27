// Package retention keeps the data of qargus within limits: it removes logs and history older than their period,
// the mirrors of removed projects and the leftovers of runs, and only inside the data directory.
package retention

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The names of the settings of the retention.
const (
	SettingLogs    = "logs"
	SettingHistory = "history"
	SettingCache   = "cache"
	SettingFiles   = core.SettingFiles
)

// Settings lists the names of the settings in the order they are shown.
var Settings = []string{SettingLogs, SettingHistory, SettingCache, SettingFiles}

// ValueDefault as the value of a setting puts it back to its default.
const ValueDefault = "default"

// The default periods, in days, the default size of the files of a run, in MB, and the highest values that can be set.
const (
	DefaultLogDays     = 14
	DefaultHistoryDays = 90
	DefaultCacheDays   = 30
	DefaultFilesMB     = core.DefaultFilesMB
	maxDays            = 36500
	maxFilesMB         = 1 << 20
)

// lastRun is the name, in the table of the settings, of the time the clean-up last started; it is no setting.
const lastRun = "last_run"

// Info is how long this machine keeps its data and the names of the settings that were changed from their default.
type Info struct {
	LogDays     int
	HistoryDays int
	CacheDays   int
	FilesMB     int // the size the files of one run may keep
	Custom      []string
}

// LogPeriod is how long a log is kept.
func (i Info) LogPeriod() time.Duration { return time.Duration(i.LogDays) * 24 * time.Hour }

// HistoryPeriod is how long a run with its results is kept.
func (i Info) HistoryPeriod() time.Duration { return time.Duration(i.HistoryDays) * 24 * time.Hour }

// CachePeriod is how long a cache of a project stays after the last run that used it.
func (i Info) CachePeriod() time.Duration { return time.Duration(i.CacheDays) * 24 * time.Hour }

// Read returns the periods in force.
func Read(ctx context.Context, s *core.Store) (Info, error) {
	info := Info{LogDays: DefaultLogDays, HistoryDays: DefaultHistoryDays, CacheDays: DefaultCacheDays, FilesMB: DefaultFilesMB}
	rows, err := s.SQL().QueryContext(ctx, `SELECT name, value FROM retention`)
	if err != nil {
		return info, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var v int
		if err := rows.Scan(&name, &v); err != nil {
			return info, err
		}
		switch name {
		case SettingLogs:
			info.LogDays = v
		case SettingHistory:
			info.HistoryDays = v
		case SettingCache:
			info.CacheDays = v
		case SettingFiles:
			info.FilesMB = v
		default:
			continue
		}
		info.Custom = append(info.Custom, name)
	}
	slices.SortFunc(info.Custom, func(a, b string) int { return slices.Index(Settings, a) - slices.Index(Settings, b) })
	return info, rows.Err()
}

func parseValue(name, value string) (int, error) {
	unit, highest := "days", maxDays
	if name == SettingFiles {
		unit, highest = "MB", maxFilesMB
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > highest {
		return 0, fmt.Errorf("%w: %s %q is not a whole number of %s from 1 to %d", core.ErrInvalid, name, value, unit, highest)
	}
	return n, nil
}

// Set changes the given settings in one step, or none of them if one value is invalid. The value ValueDefault
// puts a setting back to its default. It returns the periods in force afterwards.
func Set(ctx context.Context, s *core.Store, changes map[string]string) (Info, error) {
	days := map[string]int{}
	for name, value := range changes {
		if !slices.Contains(Settings, name) {
			return Info{}, fmt.Errorf("%w: no setting %q, use one of %s", core.ErrInvalid, name, strings.Join(Settings, ", "))
		}
		if value == ValueDefault {
			continue
		}
		n, err := parseValue(name, value)
		if err != nil {
			return Info{}, err
		}
		days[name] = n
	}
	err := s.Write(ctx, func(tx core.Tx) error {
		for name, value := range changes {
			var err error
			if value == ValueDefault {
				_, err = tx.ExecContext(ctx, `DELETE FROM retention WHERE name = ?`, name)
			} else {
				_, err = tx.ExecContext(ctx, `INSERT INTO retention (name, value) VALUES (?, ?)
					ON CONFLICT (name) DO UPDATE SET value = excluded.value`, name, days[name])
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Info{}, err
	}
	return Read(ctx, s)
}
