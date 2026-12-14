// Command statushook is the status command of the scenario: it appends the QARGUS_* variables of one call as one
// line to the file named by QARGUS_E2E_STATUS_FILE. A Go program starts without a shell on every system.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	var line []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "QARGUS_") && !strings.HasPrefix(kv, "QARGUS_E2E_") {
			line = append(line, kv)
		}
	}
	f, err := os.OpenFile(os.Getenv("QARGUS_E2E_STATUS_FILE"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	fmt.Fprintln(f, strings.Join(line, " "))
}
