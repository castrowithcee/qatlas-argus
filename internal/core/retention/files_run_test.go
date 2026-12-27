package retention

import "testing"

func TestRunFilesGoWithTheLogAndOrphansGo(t *testing.T) {
	f := newFixture(t)
	f.run("old", "test", "", "passed", 20)
	f.run("latest", "test", "", "passed", 15)
	f.run("live", "other", "", "running", 400)
	f.run("live0", "other", "", "passed", 400)
	f.hold("live")
	for _, id := range []string{"old", "latest", "live", "orphan"} {
		f.dir(20, "files", id)
	}
	// A run whose folder was made this moment.
	f.run("new", "third", "", "queued", 0)
	f.hold("new")
	f.dir(0, "files", "new")
	res := f.clean()
	if f.has(f.path("files", "old")) || f.has(f.path("files", "orphan")) {
		t.Fatal("the files of an expired run or of no run stay")
	}
	for _, id := range []string{"latest", "live", "new"} {
		if !f.has(f.path("files", id)) {
			t.Fatalf("the files of %s were removed", id)
		}
	}
	if res.Deleted[KindFiles] != 2 {
		t.Fatalf("result = %+v", res)
	}
}
