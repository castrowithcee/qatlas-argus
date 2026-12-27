package runs

import (
	"testing"
)

func TestSafeName(t *testing.T) {
	for _, name := range []string{"a.png", "shots/home page.png", ".hidden", "console.log", "com10", "ümlaut/x", "a..b"} {
		if !SafeName(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range []string{"", "/etc/passwd", "../x", "a/../x", "a/./x", "a//b", "a/", `a\b`, `..\x`, "C:x", "c:/x", "a:stream",
		"CON", "nul.txt", "x/Aux.tar.gz", "com1", "LPT9.png", "COM¹", "CON .txt", "a.", "a ", "a./b", "a\x00b", "a\nb", "a\u202eb",
		"a*b", "a?b", `a"b`, "a<b", "a|b", "\xff"} {
		if SafeName(name) {
			t.Errorf("%q is taken", name)
		}
	}
}

func TestChooseRefusesClashesAndTooMuch(t *testing.T) {
	out := FilesFetched{Limit: 30}
	got := choose([]HostFile{{"b.png", 10}, {"B.PNG", 10}, {"d/x", 5}, {"D/y", 5}, {"e", 1}, {"e/f", 1}, {"big", 100}, {"mid", 20}, {"neg", -1}, {"../up", 1}},
		nil, &out)
	names := ""
	for _, f := range got {
		names += f.Name + " "
	}
	// Sorted by name "B.PNG" comes before "b.png" and "D/y" before "d/x"; the smallest are kept.
	if names != "e D/y B.PNG " {
		t.Fatalf("chosen %q, %+v", names, out.Omitted)
	}
	counts := map[string]int{}
	for _, o := range out.Omitted {
		counts[o.Reason] = o.Count
	}
	if counts[OmitUnsafeName] != 2 || counts[OmitCollision] != 3 || counts[OmitTooLarge] != 2 {
		t.Fatalf("%+v", out.Omitted)
	}
}
