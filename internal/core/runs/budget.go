package runs

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The names of the settings of the budget.
const (
	SettingRuns    = "runs"
	SettingCPU     = "cpu"
	SettingMemory  = "memory"
	SettingTimeout = "timeout"
)

// Settings lists the names of the settings in the order they are shown.
var Settings = []string{SettingRuns, SettingCPU, SettingMemory, SettingTimeout}

// ValueDefault as the value of a setting puts it back to its default.
const ValueDefault = "default"

// Budget is what this machine allows the test runs of qargus.
type Budget struct {
	// MaxRuns is the number of runs that run at the same time.
	MaxRuns int
	// CPUPercent limits the CPU time of one run in percent of one core, 200 for two cores; 0 is no limit.
	CPUPercent int
	// MemoryMB limits the memory of one run; 0 is no limit.
	MemoryMB int
	// Timeout ends a run that takes longer.
	Timeout time.Duration
}

// BudgetInfo is the budget in force and the names of the settings that were changed from their default.
type BudgetInfo struct {
	Budget
	Custom []string
}

// DefaultBudget is the budget while nothing is set: half the cores run tests at once, no limit of CPU and
// memory, and 15 minutes per run.
func DefaultBudget() Budget {
	return Budget{MaxRuns: max(runtime.NumCPU()/2, 1), Timeout: 15 * time.Minute}
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// ReadBudget returns the budget in force.
func ReadBudget(ctx context.Context, s *core.Store) (BudgetInfo, error) {
	return readBudget(ctx, s.SQL())
}

func readBudget(ctx context.Context, q queryer) (BudgetInfo, error) {
	info := BudgetInfo{Budget: DefaultBudget()}
	rows, err := q.QueryContext(ctx, `SELECT name, value FROM budget`)
	if err != nil {
		return info, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var v int64
		if err := rows.Scan(&name, &v); err != nil {
			return info, err
		}
		switch name {
		case SettingRuns:
			info.MaxRuns = int(v)
		case SettingCPU:
			info.CPUPercent = int(v)
		case SettingMemory:
			info.MemoryMB = int(v)
		case SettingTimeout:
			info.Timeout = time.Duration(v) * time.Second
		default:
			continue
		}
		info.Custom = append(info.Custom, name)
	}
	slices.SortFunc(info.Custom, func(a, b string) int { return slices.Index(Settings, a) - slices.Index(Settings, b) })
	return info, rows.Err()
}

// parseSetting turns the value of a setting into the number that is stored: seconds for the timeout.
func parseSetting(name, value string) (int64, error) {
	if name == SettingTimeout {
		d, err := time.ParseDuration(value)
		if err != nil || d < time.Second || d%time.Second != 0 {
			return 0, fmt.Errorf("%w: the timeout %q is not a duration of whole seconds such as 90s or 15m", core.ErrInvalid, value)
		}
		return int64(d / time.Second), nil
	}
	n, err := strconv.Atoi(value)
	lowest := 0
	if name == SettingRuns {
		lowest = 1
	}
	if err != nil || n < lowest || n > 1<<24 {
		return 0, fmt.Errorf("%w: %s %q is not a whole number from %d", core.ErrInvalid, name, value, lowest)
	}
	return int64(n), nil
}

// SetBudget changes the given settings in one step, or none of them if one value is invalid. The value
// ValueDefault puts a setting back to its default. It returns the budget in force afterwards.
func SetBudget(ctx context.Context, s *core.Store, changes map[string]string) (BudgetInfo, error) {
	for name, value := range changes {
		if !slices.Contains(Settings, name) {
			return BudgetInfo{}, fmt.Errorf("%w: no setting %q, use one of %s", core.ErrInvalid, name, strings.Join(Settings, ", "))
		}
		if value == ValueDefault {
			continue
		}
		if _, err := parseSetting(name, value); err != nil {
			return BudgetInfo{}, err
		}
	}
	err := s.Write(ctx, func(tx core.Tx) error {
		for name, value := range changes {
			var err error
			if value == ValueDefault {
				_, err = tx.ExecContext(ctx, `DELETE FROM budget WHERE name = ?`, name)
			} else {
				n, _ := parseSetting(name, value)
				_, err = tx.ExecContext(ctx, `INSERT INTO budget (name, value) VALUES (?, ?)
					ON CONFLICT (name) DO UPDATE SET value = excluded.value`, name, n)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return BudgetInfo{}, err
	}
	return ReadBudget(ctx, s)
}
