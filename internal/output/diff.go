package output

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"time"

	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/pkg/model"
)

// DiffSide is one of the snapshots a diff compares, as its header says.
type DiffSide struct {
	File       string
	CapturedAt time.Time
	Hostname   string
	Version    string
	Total      int
}

// RenderDiff renders what changed from before to after: the processes new and
// gone, then those that changed, each line marked +, - or ~.
func RenderDiff(w io.Writer, before, after DiffSide, d snapshot.Diff, notes []string, color bool) {
	p := NewPrinter(w)
	blue, green, red, yellow, dim, reset := ansiString(""), ansiString(""), ansiString(""), ansiString(""), ansiString(""), ansiString("")
	if color {
		blue, green, red, yellow, dim, reset = ColorBlue, ColorGreen, ColorRed, ColorDimYellow, ColorDim, ColorReset
	}
	for _, s := range []struct {
		label string
		side  DiffSide
	}{{"Before", before}, {"After ", after}} {
		when := s.side.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00")
		p.Printf("%s%s%s      : %s · %s · %s (%s)\n", blue, s.label, reset, s.side.File, s.side.Hostname, when, plural(s.side.Total, "process", "processes"))
	}
	renderSnapshotNotes(p, notes, color)

	if d.Empty() {
		p.Printf("\nNo differences\n")
		return
	}
	section := func(title string, n int) {
		if n > 0 {
			p.Printf("\n%s%s%s (%d):\n", blue, title, reset, n)
		}
	}
	section("New", len(d.New))
	for _, proc := range d.New {
		renderDiffProcess(p, "+", green, reset, dim, proc)
	}
	section("Gone", len(d.Gone))
	for _, proc := range d.Gone {
		renderDiffProcess(p, "-", red, reset, dim, proc)
	}
	section("Changed", len(d.Changed))
	for _, c := range d.Changed {
		p.Printf("  %s~ %s%s (pid %d)\n", yellow, c.Command, reset, c.PID)
		if c.SourceBefore != nil {
			p.Printf("      Source    : %s → %s\n", sourceLabel(*c.SourceBefore), sourceLabel(c.Source))
		}
		label := "Listening :"
		for _, l := range c.ListenersAdded {
			p.Printf("      %s %s+ %s%s\n", label, green, listenerLabel(l), reset)
			label = "           "
		}
		for _, l := range c.ListenersRemoved {
			p.Printf("      %s %s- %s%s\n", label, red, listenerLabel(l), reset)
			label = "           "
		}
		label = "Warnings  :"
		for _, wn := range c.WarningsAdded {
			p.Printf("      %s %s+ %s%s\n", label, green, wn, reset)
			label = "           "
		}
		for _, wn := range c.WarningsRemoved {
			p.Printf("      %s %s- %s%s\n", label, red, wn, reset)
			label = "           "
		}
	}
}

// renderDiffProcess renders a new or gone process: its command line, source,
// listening sockets and warnings.
func renderDiffProcess(p Printer, mark string, markColor, reset, dim ansiString, proc snapshot.DiffProcess) {
	p.Printf("  %s%s %s%s (pid %d)\n", markColor, mark, proc.Command, reset, proc.PID)
	if proc.Cmdline != "" {
		p.Printf("      Command   : %s%s%s\n", dim, CommandLine(proc.Cmdline), reset)
	}
	p.Printf("      Source    : %s\n", sourceLabel(proc.Source))
	for i, l := range proc.Listeners {
		label := "Listening :"
		if i > 0 {
			label = "           "
		}
		p.Printf("      %s %s\n", label, listenerLabel(l))
	}
	for i, wn := range proc.Warnings {
		label := "Warnings  :"
		if i > 0 {
			label = "           "
		}
		p.Printf("      %s %s\n", label, wn)
	}
}

// sourceLabel is a source as the Source line names it: "nginx.service
// (systemd)", or the type alone.
func sourceLabel(s snapshot.DiffSource) string {
	if s.Name != "" && s.Name != string(s.Type) {
		return s.Name + " (" + string(s.Type) + ")"
	}
	if s.Type == "" {
		return string(model.SourceUnknown)
	}
	return string(s.Type)
}

// listenerLabel is a listening socket as "0.0.0.0:80 (TCP)" or "[::]:80 (TCP)".
func listenerLabel(l snapshot.Listener) string {
	return fmt.Sprintf("%s (%s)", net.JoinHostPort(l.Address, strconv.Itoa(l.Port)), l.Protocol)
}

// DiffToJSON renders a diff as one JSON document: the two snapshots'
// headers, New, Gone and Changed, and Notes when there are any.
func DiffToJSON(before, after DiffSide, d snapshot.Diff, notes []string) (string, error) {
	return MarshalJSON(struct {
		Before  DiffSide
		After   DiffSide
		New     []snapshot.DiffProcess
		Gone    []snapshot.DiffProcess
		Changed []snapshot.ProcessChange
		Notes   []string `json:",omitempty"`
	}{before, after, nonNil(d.New), nonNil(d.Gone), nonNil(d.Changed), notes})
}
