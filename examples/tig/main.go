// Command tig shows the commit history of the current Git repository and the
// unified diff of the selected commit. Outside a repository it falls back to a
// bundled sample history so the layout is still visible.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type commit struct {
	Hash    string
	Author  string
	When    string
	Subject string
}

var sampleCommits = []commit{
	{Hash: "a1b2c3d", Author: "Ada Lovelace", When: "2 hours ago", Subject: "Add resizable dock panels"},
	{Hash: "9f8e7d6", Author: "Grace Hopper", When: "yesterday", Subject: "Fix table sorting for numeric columns"},
	{Hash: "5c4b3a2", Author: "Alan Turing", When: "3 days ago", Subject: "Introduce streaming Markdown preview"},
	{Hash: "1a2b3c4", Author: "Ada Lovelace", When: "last week", Subject: "Split examples into standalone commands"},
}

var sampleDiff = strings.Join([]string{
	"@@ -1,6 +1,8 @@",
	" package main",
	" ",
	" func main() {",
	"-	run()",
	"+	dock := newDock()",
	"+	defer dock.Close()",
	"+	run(dock)",
	" }",
}, "\n")

type example struct {
	dir      string
	commits  []commit
	selected string
	diff     []component.DiffLine
	meta     string
	sample   bool
}

func (e *example) load() {
	hash, err := git(e.dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		e.useSample()
		return
	}
	out, err := git(e.dir, "log", "--format=%h\t%an\t%ar\t%s", "-n", "40")
	if err != nil {
		e.useSample()
		return
	}
	var commits []commit
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		commits = append(commits, commit{Hash: parts[0], Author: parts[1], When: parts[2], Subject: parts[3]})
	}
	if len(commits) == 0 {
		e.useSample()
		return
	}
	e.sample = false
	e.commits = commits
	e.selected = strings.TrimSpace(hash)
	e.selectCommit(e.selected)
}

func (e *example) useSample() {
	e.sample = true
	e.commits = sampleCommits
	e.selected = sampleCommits[0].Hash
	e.diff = component.ParseUnifiedDiff(sampleDiff)
	e.meta = "not a git repository · showing sample history"
}

func (e *example) selectCommit(hash string) {
	e.selected = hash
	if e.sample {
		e.diff = component.ParseUnifiedDiff(sampleDiff)
		e.meta = "not a git repository · showing sample history"
		return
	}
	e.meta, _ = git(e.dir, "show", "-s", "--format=%an <%ae>%n%ad%n%s", "--date=iso", hash)
	raw, err := git(e.dir, "show", "--format=", "--patch", "--unified=3", hash)
	if err != nil {
		e.diff = nil
		return
	}
	e.diff = component.ParseUnifiedDiff(raw)
}

func git(dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir}, args...)
	out, err := exec.Command("git", full...).Output()
	return string(out), err
}

func main() {
	e := &example{}
	if wd, err := os.Getwd(); err == nil {
		e.dir = wd
	}
	e.load()

	demo.Run("tig", 1180, 780, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)

		cols := []component.TableColumn{
			{ID: "hash", Header: "Commit", Width: 92},
			{ID: "author", Header: "Author", Width: 130},
			{ID: "when", Header: "When", Width: 110},
			{ID: "subject", Header: "Subject", Width: 300},
		}
		rows := make([]component.TableRow, 0, len(e.commits))
		for _, c := range e.commits {
			rows = append(rows, component.TableRow{
				ID: c.Hash,
				Cells: map[string]string{
					"hash":    c.Hash,
					"author":  c.Author,
					"when":    c.When,
					"subject": c.Subject,
				},
			})
		}
		table := component.NewTable(cols, rows).
			ZebraStripes().Bordered().Height(600).
			SelectedID(e.selected).
			OnRowClick(func(row component.TableRow, win *gpui.Window) {
				e.selectCommit(row.ID)
				win.Refresh()
			})

		refresh := component.NewButton("Refresh").Variant(component.ButtonOutline).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				e.load()
				win.Refresh()
			})

		header := elements.NewDiv().Flex().ItemsCenter().Gap_3().Px_4().Py_2().
			BorderB(demo.Px(1)).Children(
			component.NewLabel("tig").SemiBold(),
			component.NewLabel(e.dir).Muted().Size(component.SizeXs),
			elements.NewDiv().Flex1(),
			refresh,
		)
		header.StyleRef().SetBorderColor(t.Border)

		left := elements.NewDiv().FlexCol().W(demo.Len(680)).FlexShrink(0).
			Children(table)
		left.StyleRef().BorderR(demo.Px(1))
		left.StyleRef().SetBorderColor(t.Border)

		diffTitle := component.NewLabel(e.selected).Mono().Size(component.SizeSm)
		var meta gpui.Element = component.NewLabel(e.meta).Muted().Size(component.SizeXs)
		var diff gpui.Element = component.NewLabel("No changes to show.").Muted().Size(component.SizeSm)
		if len(e.diff) > 0 {
			diff = component.NewDiff(e.diff).ShowLineNumbers().Width(760)
		}

		right := elements.NewDiv().FlexCol().Flex1().MinW_0().Gap_3().P_4()
		right.Children(
			elements.NewDiv().FlexCol().Gap_1().Children(diffTitle, meta),
			component.NewScrollable(elements.NewDiv().W(demo.Len(760)).Child(diff)).Vertical().Height(600),
		)

		status := component.NewStatusBar().
			Left(component.NewLabel(fmt.Sprintf("%d commits", len(e.commits))).Size(component.SizeXs)).
			Right(component.NewLabel(e.selected).Muted().Size(component.SizeXs))

		body := elements.NewDiv().Flex().Flex1().MinH_0().Children(left, right)
		page := elements.NewDiv().FlexCol().Size_Full().Children(header, body, status)
		return demo.WindowPage(w, page)
	})
}
