package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

func problemRow(f kit.Finding) output.Row {
	return output.Row{"severity": string(f.Severity), "id": f.ID, "subject": f.Subject, "cause": f.Cause,
		"next_step": f.NextStep}
}

// reportProblems runs the self-check and writes what it found to w, in one write. It never fails, as its callers
// go on whatever it finds, and it writes nothing where ctx was cancelled.
func reportProblems(ctx context.Context, w io.Writer) {
	problems, err := doctor.Problems(ctx, doctorOptions)
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	var b bytes.Buffer
	if len(problems) > 0 {
		rows := make([]output.Row, len(problems))
		for i, f := range problems {
			rows[i] = problemRow(f)
		}
		b.WriteString("The self-check found problems; `qargus doctor` shows all checks.\n")
		// The table of the kit defangs foreign text as it does for doctor.
		if encodeErr := output.Encode(&b, output.FormatTable, output.Collection{
			Columns: []string{"severity", "id", "subject", "cause", "next_step"}, Rows: rows}); encodeErr != nil {
			err = encodeErr
		}
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		b.WriteString("The self-check did not finish in time; run `qargus doctor` for all checks.\n")
	case err != nil:
		fmt.Fprintf(&b, "The self-check failed: %v\n", err)
	}
	_, _ = w.Write(b.Bytes())
}
