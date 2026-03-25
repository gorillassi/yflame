package flame

import (
	"strings"
	"testing"
)

func TestParseCollapsed(t *testing.T) {
	input := "main;foo;bar 10\nmain;foo;baz 20\nmain;qux 5\n"
	root, err := ParseCollapsed(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	if root.Total != 35 {
		t.Errorf("root.Total = %d, want 35", root.Total)
	}

	if len(root.Children) != 1 {
		t.Fatalf("root.Children = %d, want 1 (main)", len(root.Children))
	}

	main := root.Children[0]
	if main.Name != "main" || main.Total != 35 {
		t.Errorf("main = {%s, %d}, want {main, 35}", main.Name, main.Total)
	}

	if len(main.Children) != 2 {
		t.Fatalf("main.Children = %d, want 2", len(main.Children))
	}

	foo := main.Children[0]
	if foo.Name != "foo" || foo.Total != 30 {
		t.Errorf("foo = {%s, %d}, want {foo, 30}", foo.Name, foo.Total)
	}

	qux := main.Children[1]
	if qux.Name != "qux" || qux.Total != 5 {
		t.Errorf("qux = {%s, %d}, want {qux, 5}", qux.Name, qux.Total)
	}
}

func TestParseCollapsedSkipsComments(t *testing.T) {
	input := "# comment\nmain;foo 10\n\nmain;bar 20\n"
	root, err := ParseCollapsed(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	if root.Total != 30 {
		t.Errorf("root.Total = %d, want 30", root.Total)
	}
}

func TestSearch(t *testing.T) {
	input := "main;foo;bar 10\nmain;baz;bar 20\nmain;qux 5\n"
	root, _ := ParseCollapsed(strings.NewReader(input))
	matches := Search(root, "bar")

	if len(matches) != 2 {
		t.Errorf("Search(bar) = %d matches, want 2", len(matches))
	}
}

func TestMaxDepth(t *testing.T) {
	input := "a;b;c;d 1\na;b 2\n"
	root, _ := ParseCollapsed(strings.NewReader(input))
	if d := MaxDepth(root); d != 4 {
		t.Errorf("MaxDepth = %d, want 4", d)
	}
}
