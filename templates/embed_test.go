package templates_test

import (
	"io/fs"
	"testing"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/templates"
)

func TestEverySlotHasTemplate(t *testing.T) {
	dirs := []string{"base", "contracts", "infra"}
	for _, l := range domain.Layers() {
		for _, s := range domain.Stacks(l) {
			if s != domain.None {
				dirs = append(dirs, domain.Slot{Layer: l, Stack: s}.TemplateDir())
			}
		}
	}
	for _, d := range dirs {
		fi, err := fs.Stat(templates.FS, d)
		if err != nil || !fi.IsDir() {
			t.Errorf("missing template dir %q: %v", d, err)
		}
	}
}
