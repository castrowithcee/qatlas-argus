package code

import (
	"fmt"
	"strings"
	"testing"
)

const pySample = `import os

@decorator
def plain(a, b):
    """Docstring with if and for."""
    if a and b or a:  # if in a comment
        return "if for while"
    return [x for x in b if x]

class Cart:
    def add(self, x):
        def inner(y):
            return y if y else 0
        f = lambda z: z and x
        for i in x:
            pass
        return inner(x)

    async def size(self):
        return 0

def multi(
    a,
):
    while a:
        try:
            pass
        except ValueError:
            pass
`

const rbSample = `# if in a comment
module Shop
  class Cart
    def add(x)
      puts "if while end" # end
      if x && x > 1 || x.nil?
        x = 1 unless x
      end
      items.each do |i|
        i.times { |j| j }
      end
      y = x ? 1 : 2
      return y
    end

    def self.build = new

    def size() = 0

    def name=(v)
      @name = v if v
    end
  end
end

def top(a)
  case a
  when 1 then :end
  when 2
    begin
      a
    rescue => e
      e
    end
  end
  while a do a = nil end
end
`

func scriptFuncs(t *testing.T, find funcFinder, src string) string {
	t.Helper()
	got, err := find("a", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var text []string
	for _, f := range got {
		text = append(text, fmt.Sprintf("%s %d-%d %d", f.Name, f.Start, f.End, f.Complexity))
	}
	return strings.Join(text, ", ")
}

func TestPythonFuncs(t *testing.T) {
	// plain: 1 + if + and + or + comprehension for and if. add: 1 + the if and the and of the inner parts + for.
	want := "plain 4-8 6, Cart.add 11-17 4, Cart.size 19-20 1, multi 22-29 3"
	for name, src := range map[string]string{
		"lf":   pySample,
		"crlf": strings.ReplaceAll(pySample, "\n", "\r\n"),
		"tabs": strings.ReplaceAll(pySample, "    ", "\t"),
	} {
		if got := scriptFuncs(t, pythonFuncs, src); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestRubyFuncs(t *testing.T) {
	// add: 1 + if + && + || + unless + ternary. top: 1 + two when + rescue + while.
	want := "Cart.add 4-14 6, Cart.build 16-16 1, Cart.size 18-18 1, Cart.name= 20-22 2, top 26-37 5"
	for name, src := range map[string]string{
		"lf":   rbSample,
		"crlf": strings.ReplaceAll(rbSample, "\n", "\r\n"),
		"tabs": strings.ReplaceAll(rbSample, "  ", "\t"),
	} {
		if got := scriptFuncs(t, rubyFuncs, src); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestScriptFuncsReachRulesAndLongest(t *testing.T) {
	py := "def long():\n" + strings.Repeat("    x = 1\n", 70)
	rb := "def busy(a)\n" + strings.Repeat("  a = 1 if a\n", 15) + "end\n"
	s, p := shop(t, map[string]string{"a.py": py, "b.rb": rb})
	got := violations(t, s, p)
	if len(got) != 2 || got["a.py:long func-lines"].Value != 71 || got["b.rb:busy func-complexity"].Value != 16 {
		t.Fatalf("%v", got)
	}
}
