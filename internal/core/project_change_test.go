package core

import (
	"context"
	"errors"
	"testing"
)

func seenRefs(t *testing.T, s *Store, id string) (seeded, seen int) {
	t.Helper()
	if err := s.SQL().QueryRow(`SELECT watch_seeded, (SELECT COUNT(*) FROM watch_seen WHERE project_id = projects.id)
		FROM projects WHERE id = ?`, id).Scan(&seeded, &seen); err != nil {
		t.Fatal(err)
	}
	return seeded, seen
}

// watchedProject is a project whose watched refs were noted once.
func watchedProject(t *testing.T) (*Store, Project) {
	t.Helper()
	ctx, s := context.Background(), openTemp(t)
	p, err := s.AddProject(ctx, mkProject(t, "shop"), "")
	if err != nil {
		t.Fatal(err)
	}
	if p, err = s.SetWatch(ctx, p.Name, WatchChange{Branches: sp("main"), Recipe: sp("check")}); err != nil {
		t.Fatal(err)
	}
	if err := s.seed(ctx, p, map[string]string{"refs/heads/main": "a1"}); err != nil {
		t.Fatal(err)
	}
	return s, p
}

func nothingMore(Tx) error { return nil }

func TestChangeProjectIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	s, p := watchedProject(t)
	for setting, c := range map[string]ProjectChange{
		SettingJUnit:         {StatusCommand: sp("report"), JUnit: sp("../x.xml")},
		SettingRemote:        {JUnit: sp("out/*.xml"), Remote: sp("-x")},
		SettingStatusCommand: {JUnit: sp("out/*.xml"), StatusCommand: sp("-x")},
		SettingWatchBranches: {JUnit: sp("out/*.xml"), Watch: WatchChange{Branches: sp("a..b")}},
		SettingWatchTags:     {JUnit: sp("out/*.xml"), Watch: WatchChange{Tags: sp("a..b")}},
		SettingWatchRecipe:   {JUnit: sp("out/*.xml"), Watch: WatchChange{Branches: sp("dev"), Recipe: sp("")}},
		SettingWatchInterval: {JUnit: sp("out/*.xml"), Watch: WatchChange{Branches: sp("dev"), Interval: ip(5)}},
	} {
		err := s.ChangeProject(ctx, p.ID, c, nothingMore)
		var refused *SettingError
		if !errors.As(err, &refused) || refused.Setting != setting || !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", setting, err)
		}
	}
	later := errors.New("later")
	if err := s.ChangeProject(ctx, p.ID, ProjectChange{JUnit: sp("out/*.xml"), Watch: WatchChange{Tags: sp("v*")}},
		func(Tx) error { return later }); !errors.Is(err, later) {
		t.Errorf("err %v", err)
	}
	got, err := s.FindProject(ctx, "shop")
	if err != nil || got.JUnit != "" || got.StatusCommand != "" || len(got.Watch.Rules[0].Tags) != 0 || got.Watch.Rules[0].Branches[0] != "main" {
		t.Fatalf("a refused change left %+v, err %v", got, err)
	}
	if seeded, seen := seenRefs(t, s, p.ID); seeded != 1 || seen != 1 {
		t.Fatalf("a refused change dropped the noted refs: seeded %d, seen %d", seeded, seen)
	}
}

func TestChangeProjectKeepsTheNotedRefsUnlessAPatternIsNamed(t *testing.T) {
	ctx := context.Background()
	s, p := watchedProject(t)
	for _, c := range []ProjectChange{
		{StatusCommand: sp("report")}, {JUnit: sp("out/*.xml"), Remote: sp("upstream")},
		{Watch: WatchChange{Recipe: sp("all"), Interval: ip(90)}},
	} {
		if err := s.ChangeProject(ctx, p.ID, c, nothingMore); err != nil {
			t.Fatal(err)
		}
		if seeded, seen := seenRefs(t, s, p.ID); seeded != 1 || seen != 1 {
			t.Fatalf("%+v dropped the noted refs", c)
		}
	}
	got, _ := s.FindProject(ctx, "shop")
	if got.StatusCommand != "report" || got.JUnit != "out/*.xml" || got.Remote != "upstream" || got.Watch.Rules[0].Recipe != "all" || got.Watch.Interval != 90 {
		t.Fatalf("stored %+v", got)
	}
	if err := s.ChangeProject(ctx, p.ID, ProjectChange{Watch: WatchChange{Branches: sp("main")}}, nothingMore); err != nil {
		t.Fatal(err)
	}
	if seeded, seen := seenRefs(t, s, p.ID); seeded != 0 || seen != 0 {
		t.Fatal("naming a pattern keeps the noted refs")
	}
	if err := s.ChangeProject(ctx, "gone", ProjectChange{}, nothingMore); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}
