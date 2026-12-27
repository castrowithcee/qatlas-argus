package core

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// The doctor asks a remote without the agent, while the process keeps it.
func TestWithoutSSHAgent(t *testing.T) {
	dir := t.TempDir()
	testgit.Init(t, dir)
	t.Setenv(sshAgentEnv, "/nowhere/agent")
	t.Setenv("GIT_SSH_COMMAND", "ssh")
	env, err := gitRemote(WithoutSSHAgent(context.Background()), dir, dir, "-c", "alias.e=!env", "e")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{sshAgentEnv + "=\n", "IdentityAgent=none", "BatchMode=yes"} {
		if !strings.Contains(strings.ReplaceAll(env, "\r", ""), want) {
			t.Errorf("environment lacks %q", want)
		}
	}
}

func TestMigrateStoreTakesOverAnOlderDatabase(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	if err := MigrateStore(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, dbFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a database was created: %v", err)
	}
	b, err := migrationFiles.ReadFile("migrations/0001_projects.sql")
	if err != nil {
		t.Fatal(err)
	}
	old, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{
		Migrations: fstest.MapFS{"0001_projects.sql": &fstest.MapFile{Data: b}}, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	old.Close()
	if _, err := OpenStoreReadOnly(ctx, dir); !errors.Is(err, ErrSchema) {
		t.Fatalf("older database: %v", err)
	}
	if err := MigrateStore(ctx, dir); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStoreReadOnly(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
}
