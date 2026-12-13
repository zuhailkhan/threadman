package cli

import (
	"fmt"
	"io"

	"github.com/zuhailkhan/threadman/internal/domain"
	"github.com/zuhailkhan/threadman/internal/project"
)

func scopeFor(all bool) *project.Matcher {
	if all {
		return nil
	}
	return project.FromWorkingDir()
}

func applyScope(threads []domain.Thread, scope *project.Matcher, note io.Writer) []domain.Thread {
	if scope == nil {
		return threads
	}
	kept := make([]domain.Thread, 0, len(threads))
	for _, t := range threads {
		if scope.Match(t.WorkspacePath) {
			kept = append(kept, t)
		}
	}
	fmt.Fprintf(note, "scoped to %s · --all for every project\n", scope.Project().Name)
	return kept
}
