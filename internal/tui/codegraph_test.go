package tui

import (
	"testing"

	"github.com/winnstorm/gabitotl/internal/codegraph"
	"github.com/winnstorm/gabitotl/internal/installer"
)

func TestPlanAnnouncesTheCodeGraphDownload(t *testing.T) {
	notice := msgs.Format("note."+installer.NoteCodeGraphDownload, "detail", codegraph.Version)
	for _, missing := range []bool{true, false} {
		mc := newMachine(t)
		if missing {
			dir := t.TempDir()
			mc.env.CodeGraphSetup = &codegraph.Installer{
				Ports: codegraph.Ports{Look: mc.env.LookPath}, GOOS: "linux", GOARCH: "amd64", Root: dir, LinkDir: dir,
			}
		}
		d := newDriver(t, mc.config(opts()))
		d.settle()
		toPlan(t, d, "tui.persona.keep")
		if d.has(notice) != missing {
			t.Errorf("missing=%v: notice shown=%v\n%s", missing, !missing, d.view())
		}
	}
}
