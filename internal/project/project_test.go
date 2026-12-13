package project

import (
	"os"
	"path/filepath"
	"testing"
)

type fixture struct {
	base     string
	repo     string
	worktree string
	gone     string
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{
		base:     base,
		repo:     filepath.Join(base, "threadman"),
		worktree: filepath.Join(base, "worktrees", "threadman-feat"),
		gone:     filepath.Join(base, "worktrees", "threadman-gone"),
	}
	git := filepath.Join(f.repo, ".git")
	mkdir(t, filepath.Join(git, "objects"))
	mkdir(t, filepath.Join(f.repo, "internal", "tui"))

	write(t, filepath.Join(git, "worktrees", "feat", "commondir"), "../..\n")
	write(t, filepath.Join(git, "worktrees", "feat", "gitdir"), filepath.Join(f.worktree, ".git")+"\n")
	write(t, filepath.Join(f.worktree, ".git"), "gitdir: "+filepath.Join(git, "worktrees", "feat")+"\n")

	write(t, filepath.Join(git, "worktrees", "gone", "commondir"), "../..\n")
	write(t, filepath.Join(git, "worktrees", "gone", "gitdir"), filepath.Join(f.gone, ".git")+"\n")

	mkdir(t, filepath.Join(base, "elsewhere", "threadman", ".git"))
	mkdir(t, filepath.Join(base, "threadman-old", ".git"))
	mkdir(t, filepath.Join(base, "plain"))
	write(t, filepath.Join(base, "bad", ".git"), "nonsense\n")
	if err := os.Symlink(f.repo, filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestResolveRepoRootAndSubdir(t *testing.T) {
	f := newFixture(t)
	for _, dir := range []string{f.repo, filepath.Join(f.repo, "internal", "tui")} {
		p, ok := Resolve(dir)
		if !ok {
			t.Fatalf("Resolve(%s) found no project", dir)
		}
		if p.Name != "threadman" || p.Root != f.repo || p.CommonDir != filepath.Join(f.repo, ".git") {
			t.Errorf("Resolve(%s) = %+v", dir, p)
		}
	}
}

func TestResolveWorktreeSharesCommonDir(t *testing.T) {
	f := newFixture(t)
	p, ok := Resolve(f.worktree)
	if !ok {
		t.Fatal("worktree not resolved")
	}
	if p.Name != "threadman" || p.Root != f.worktree || p.CommonDir != filepath.Join(f.repo, ".git") {
		t.Errorf("worktree resolved to %+v", p)
	}
	want := map[string]bool{f.repo: true, f.worktree: true, f.gone: true}
	if len(p.Roots) != len(want) {
		t.Fatalf("roots = %v", p.Roots)
	}
	for _, r := range p.Roots {
		if !want[r] {
			t.Errorf("unexpected root %s", r)
		}
	}
}

func TestResolveSymlinkedPath(t *testing.T) {
	f := newFixture(t)
	p, ok := Resolve(filepath.Join(f.base, "link"))
	if !ok || p.CommonDir != filepath.Join(f.repo, ".git") {
		t.Errorf("symlinked path resolved to %+v, %v", p, ok)
	}
}

func TestResolveNoProject(t *testing.T) {
	f := newFixture(t)
	for _, dir := range []string{filepath.Join(f.base, "plain"), filepath.Join(f.base, "bad"), ""} {
		if p, ok := Resolve(dir); ok {
			t.Errorf("Resolve(%q) = %+v, want none", dir, p)
		}
	}
}

func TestMatcher(t *testing.T) {
	f := newFixture(t)
	p, ok := Resolve(f.repo)
	if !ok {
		t.Fatal("repo not resolved")
	}
	m := NewMatcher(p)
	cases := []struct {
		workspace string
		want      bool
	}{
		{f.repo, true},
		{filepath.Join(f.repo, "internal", "tui"), true},
		{filepath.Join(f.repo, "deleted", "dir"), true},
		{f.worktree, true},
		{filepath.Join(f.gone, "sub"), true},
		{filepath.Join(f.base, "link"), true},
		{filepath.Join(f.base, "elsewhere", "threadman"), false},
		{filepath.Join(f.base, "threadman-old"), false},
		{filepath.Join(f.base, "threadman-older", "x"), false},
		{filepath.Join(f.base, "plain"), false},
		{"", false},
	}
	for _, c := range cases {
		if got := m.Match(c.workspace); got != c.want {
			t.Errorf("Match(%q) = %v, want %v", c.workspace, got, c.want)
		}
	}
}

func TestMatcherCachesResults(t *testing.T) {
	f := newFixture(t)
	p, _ := Resolve(f.repo)
	m := NewMatcher(p)
	ws := filepath.Join(f.repo, "internal", "tui")
	if !m.Match(ws) {
		t.Fatal("expected match")
	}
	if err := os.RemoveAll(filepath.Join(f.repo, ".git")); err != nil {
		t.Fatal(err)
	}
	if !m.Match(ws) {
		t.Error("second Match should come from the cache")
	}
}

func TestFromWorkingDir(t *testing.T) {
	f := newFixture(t)
	t.Chdir(filepath.Join(f.repo, "internal"))
	m := FromWorkingDir()
	if m == nil || m.Project().Name != "threadman" {
		t.Fatalf("FromWorkingDir in repo = %+v", m)
	}
	t.Chdir(filepath.Join(f.base, "plain"))
	if m := FromWorkingDir(); m != nil {
		t.Errorf("FromWorkingDir outside a repo = %+v, want nil", m.Project())
	}
}
