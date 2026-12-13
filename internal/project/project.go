package project

import (
	"os"
	"path/filepath"
	"strings"
)

type Project struct {
	Name      string
	Root      string
	CommonDir string
	Roots     []string
}

func Resolve(dir string) (Project, bool) {
	if dir == "" {
		return Project{}, false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Project{}, false
	}
	dir = canonical(abs)
	for {
		dotGit := filepath.Join(dir, ".git")
		if info, err := os.Stat(dotGit); err == nil {
			return fromDotGit(dir, dotGit, info.IsDir())
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Project{}, false
		}
		dir = parent
	}
}

func canonical(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func fromDotGit(root, dotGit string, isDir bool) (Project, bool) {
	common := dotGit
	if !isDir {
		gitDir, ok := readPointer(dotGit, "gitdir:")
		if !ok {
			return Project{}, false
		}
		if info, err := os.Stat(gitDir); err != nil || !info.IsDir() {
			return Project{}, false
		}
		common = gitDir
		if c, ok := readPointer(filepath.Join(gitDir, "commondir"), ""); ok {
			common = c
		}
	}
	common = canonical(common)
	main := root
	if filepath.Base(common) == ".git" {
		main = filepath.Dir(common)
	}
	return Project{
		Name:      filepath.Base(main),
		Root:      root,
		CommonDir: common,
		Roots:     roots(common, main, root),
	}, true
}

func readPointer(path, prefix string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	target := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	if target == "" {
		return "", false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return canonical(target), true
}

func roots(common string, known ...string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, k := range known {
		add(k)
	}
	entries, _ := os.ReadDir(filepath.Join(common, "worktrees"))
	for _, e := range entries {
		if dotGit, ok := readPointer(filepath.Join(common, "worktrees", e.Name(), "gitdir"), ""); ok {
			add(filepath.Dir(dotGit))
		}
	}
	return out
}
