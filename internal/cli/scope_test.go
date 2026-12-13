package cli

import (
	"bytes"
	"testing"

	"github.com/zuhailkhan/threadman/internal/domain"
	"github.com/zuhailkhan/threadman/internal/project"
)

func TestApplyScopeFilters(t *testing.T) {
	root := "/nonexistent-threadman-test/threadman"
	scope := project.NewMatcher(project.Project{Name: "threadman", Root: root, CommonDir: root + "/.git", Roots: []string{root}})
	threads := []domain.Thread{
		{ID: "a", WorkspacePath: root + "/internal"},
		{ID: "b", WorkspacePath: "/nonexistent-threadman-test/other"},
	}
	var note bytes.Buffer
	got := applyScope(threads, scope, &note)
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("applyScope kept %v", got)
	}
	if note.String() != "scoped to threadman · --all for every project\n" {
		t.Errorf("note = %q", note.String())
	}
}

func TestApplyScopeNilKeepsAll(t *testing.T) {
	threads := []domain.Thread{{ID: "a"}, {ID: "b"}}
	var note bytes.Buffer
	if got := applyScope(threads, nil, &note); len(got) != 2 {
		t.Fatalf("nil scope kept %d threads", len(got))
	}
	if note.Len() != 0 {
		t.Errorf("nil scope wrote %q", note.String())
	}
}

func TestScopeForAll(t *testing.T) {
	if scopeFor(true) != nil {
		t.Error("--all must disable scoping")
	}
}
