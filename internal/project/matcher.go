package project

import (
	"os"
	"path/filepath"
	"strings"
)

type Matcher struct {
	project Project
	cache   map[string]bool
}

func NewMatcher(p Project) *Matcher {
	return &Matcher{project: p, cache: map[string]bool{}}
}

func FromWorkingDir() *Matcher {
	wd, err := os.Getwd()
	if err != nil {
		return nil
	}
	p, ok := Resolve(wd)
	if !ok {
		return nil
	}
	return NewMatcher(p)
}

func (m *Matcher) Project() Project {
	return m.project
}

func (m *Matcher) Match(workspace string) bool {
	if workspace == "" {
		return false
	}
	if v, ok := m.cache[workspace]; ok {
		return v
	}
	v := m.match(workspace)
	m.cache[workspace] = v
	return v
}

func (m *Matcher) match(workspace string) bool {
	if _, err := os.Stat(workspace); err == nil {
		p, ok := Resolve(workspace)
		return ok && p.CommonDir == m.project.CommonDir
	}
	w := filepath.Clean(workspace)
	for _, r := range m.project.Roots {
		if w == r || strings.HasPrefix(w, r+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
