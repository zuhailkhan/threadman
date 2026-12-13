package tui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zuhailkhan/threadman/internal/domain"
	"github.com/zuhailkhan/threadman/internal/project"
)

const scopeRoot = "/nonexistent-threadman-test/threadman"

func testScope() *project.Matcher {
	return project.NewMatcher(project.Project{
		Name:      "threadman",
		Root:      scopeRoot,
		CommonDir: scopeRoot + "/.git",
		Roots:     []string{scopeRoot},
	})
}

func inWorkspace(th domain.Thread, ws string) domain.Thread {
	th.WorkspacePath = ws
	return th
}

func scopedModel(t *testing.T, threads ...domain.Thread) Model {
	t.Helper()
	m := listModel(t)
	m.threads = threads
	m.groups = buildGroups(threads)
	m.scope = testScope()
	m.scoped = true
	m.applyFilter()
	return m
}

func ctrlA(t *testing.T, m Model) Model {
	t.Helper()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
	return asModel(next)
}

func TestScopeHidesOtherProjects(t *testing.T) {
	now := time.Now()
	m := scopedModel(t,
		inWorkspace(thread("claude-1", "claude", "here", now, "a"), scopeRoot+"/internal"),
		inWorkspace(thread("claude-2", "claude", "there", now, "b"), "/nonexistent-threadman-test/other"),
		inWorkspace(thread("pi-1", "pi", "nowhere", now, "c"), ""))
	if len(m.filteredGroups) != 1 || m.filteredGroups[0].Primary.Title != "here" {
		t.Fatalf("scoped list = %d rows", len(m.filteredGroups))
	}
}

func TestCtrlATogglesScope(t *testing.T) {
	now := time.Now()
	m := scopedModel(t,
		inWorkspace(thread("claude-1", "claude", "here", now, "a"), scopeRoot),
		inWorkspace(thread("claude-2", "claude", "there", now, "b"), "/elsewhere"))
	m = ctrlA(t, m)
	if m.scoped || len(m.filteredGroups) != 2 {
		t.Fatalf("after ctrl+a: scoped=%v rows=%d", m.scoped, len(m.filteredGroups))
	}
	m.state = stateSearch
	m = ctrlA(t, m)
	if !m.scoped || len(m.filteredGroups) != 1 {
		t.Fatalf("ctrl+a in search: scoped=%v rows=%d", m.scoped, len(m.filteredGroups))
	}
	if m.query != "" {
		t.Errorf("ctrl+a must not type into the query, got %q", m.query)
	}
}

func TestSearchKeysKeepScope(t *testing.T) {
	now := time.Now()
	m := scopedModel(t, inWorkspace(thread("claude-1", "claude", "here", now, "a"), scopeRoot))
	m, _ = press(t, m, "/")
	m, _ = press(t, m, "x")
	m, _ = press(t, m, "esc")
	m, _ = press(t, m, "esc")
	if !m.scoped {
		t.Error("/ and esc must leave the scope on")
	}
}

func TestScopeKeepsMergedGroupWithOneMatch(t *testing.T) {
	now := time.Now()
	a := inWorkspace(thread("claude-1", "claude", "merged", now, "a"), "/elsewhere")
	b := inWorkspace(thread("pi-1", "pi", "merged", now, "b"), scopeRoot+"/x")
	a.CanonicalID, b.CanonicalID = "claude-1", "claude-1"
	m := scopedModel(t, a, b)
	if len(m.filteredGroups) != 1 {
		t.Fatalf("merged group with a matching member should stay, got %d rows", len(m.filteredGroups))
	}
}

func TestCtrlAWithoutScopeDoesNothing(t *testing.T) {
	now := time.Now()
	m := listModel(t, thread("claude-1", "claude", "one", now, "a"))
	m = ctrlA(t, m)
	if m.scoped || len(m.filteredGroups) != 1 {
		t.Fatalf("no scope: scoped=%v rows=%d", m.scoped, len(m.filteredGroups))
	}
}
