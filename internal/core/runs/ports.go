package runs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// portLow and portHigh bound the ports given to runs. The range lies below 32768, where Linux starts handing
// out ports for outgoing connections, and so clear of the ranges of Windows and macOS above 49152. They are
// variables so a test can use a small range of its own.
var portLow, portHigh = 20000, 29999

// portEnvPrefix starts the names of the variables a run gets its ports in: QARGUS_PORT_1, QARGUS_PORT_2, ...
const portEnvPrefix = "QARGUS_PORT_"

// allocatePorts picks the ports the project of the run takes, free of those of queued and running runs and
// free to bind on 127.0.0.1, and stores them with the run. It runs in the write transaction that grants the run
// its place, so runs started by other processes never get the same port. A port is given back by the end of the
// run: the run is no longer queued or running then.
func allocatePorts(ctx context.Context, tx core.Tx, run string) ([]int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT port_count FROM projects WHERE id = (SELECT project_id FROM runs WHERE id = ?)`, run).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) || err == nil && n == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	taken, err := takenPorts(ctx, tx)
	if err != nil {
		return nil, err
	}
	span := portHigh - portLow + 1
	start := rand.IntN(span) // a random start keeps the next run off the port a run has just given back
	var ports []int
	for i := 0; i < span && len(ports) < n; i++ {
		p := portLow + (start+i)%span
		if !taken[p] && bindable(p) {
			ports = append(ports, p)
		}
	}
	if len(ports) < n {
		return nil, fmt.Errorf("only %d of the %d ports for the run are free between %d and %d", len(ports), n, portLow, portHigh)
	}
	list := make([]string, n)
	for i, p := range ports {
		list[i] = strconv.Itoa(p)
	}
	_, err = tx.ExecContext(ctx, `UPDATE runs SET ports = ? WHERE id = ?`, strings.Join(list, ","), run)
	return ports, err
}

// takenPorts are the ports of the runs that are queued or running.
func takenPorts(ctx context.Context, tx core.Tx) (map[int]bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT ports FROM runs WHERE ports IS NOT NULL AND state IN ('queued', 'running')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	taken := map[int]bool{}
	for rows.Next() {
		var list string
		if err := rows.Scan(&list); err != nil {
			return nil, err
		}
		for _, f := range strings.Split(list, ",") {
			if p, err := strconv.Atoi(f); err == nil {
				taken[p] = true
			}
		}
	}
	return taken, rows.Err()
}

// bindable reports whether a listener can take the port on 127.0.0.1 now.
func bindable(port int) bool {
	l, err := listenConfig().Listen(context.Background(), "tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = l.Close()
	return true
}

// runEnv is the environment of a recipe: that of qargus, with the port variables of an outer run dropped, plus
// the ports of this run.
func runEnv(ports []int) []string {
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, portEnvPrefix) {
			env = append(env, e)
		}
	}
	for i, p := range ports {
		env = append(env, portEnvPrefix+strconv.Itoa(i+1)+"="+strconv.Itoa(p))
	}
	return env
}
