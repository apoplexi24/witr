package snapshot

import (
	"cmp"
	"slices"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Diff is what changed between two snapshots: the processes only the later
// one has (New), those only the earlier one has (Gone), and the processes in
// both whose source, listening sockets or warnings changed.
type Diff struct {
	New     []DiffProcess
	Gone    []DiffProcess
	Changed []ProcessChange
}

// Empty reports whether the snapshots differ in nothing Compare looks at.
func (d Diff) Empty() bool { return len(d.New)+len(d.Gone)+len(d.Changed) == 0 }

// DiffProcess is a process as a diff shows it.
type DiffProcess struct {
	PID       int
	Command   string
	Cmdline   string    `json:",omitempty"`
	User      string    `json:",omitempty"`
	StartedAt time.Time `json:",omitzero"`
	Source    DiffSource
	Listeners []Listener `json:",omitempty"`
	Warnings  []string   `json:",omitempty"`
}

// DiffSource is what started a process: its type and name (a container by
// its own name, as --summary groups it).
type DiffSource struct {
	Type model.SourceType
	Name string `json:",omitempty"`
}

// Listener is a socket accepting connections or datagrams.
type Listener struct {
	Protocol string
	Address  string
	Port     int
}

// ProcessChange is a process in both snapshots, as the later one shows it,
// with what changed: SourceBefore is set when its source did.
type ProcessChange struct {
	DiffProcess
	SourceBefore     *DiffSource `json:",omitempty"`
	ListenersAdded   []Listener  `json:",omitempty"`
	ListenersRemoved []Listener  `json:",omitempty"`
	WarningsAdded    []string    `json:",omitempty"`
	WarningsRemoved  []string    `json:",omitempty"`
}

// Compare diffs two snapshots' processes. A process is the same one in both
// when its PID and start time match, so a PID reused by a newer process is
// one gone and one new. Each list is in PID order.
func Compare(before, after []model.Result) Diff {
	old := make(map[int]model.Result, len(before))
	for _, r := range before {
		old[r.Process.PID] = r
	}
	d := Diff{New: []DiffProcess{}, Gone: []DiffProcess{}, Changed: []ProcessChange{}}
	kept := map[int]bool{}
	for _, r := range sortedByPID(after) {
		b, ok := old[r.Process.PID]
		if !ok || !sameProcess(b.Process, r.Process) {
			d.New = append(d.New, diffProcess(r))
			continue
		}
		kept[r.Process.PID] = true
		if c, changed := change(b, r); changed {
			d.Changed = append(d.Changed, c)
		}
	}
	for _, r := range sortedByPID(before) {
		if !kept[r.Process.PID] {
			d.Gone = append(d.Gone, diffProcess(r))
		}
	}
	return d
}

// sameProcess reports whether a and b, with the same PID, are one process.
// Start times may be read a little differently from one run to the next (on
// Linux they're worked out from the boot time), so a second apart is the
// same; without a start time, the command has to match.
func sameProcess(a, b model.Process) bool {
	if a.StartedAt.IsZero() || b.StartedAt.IsZero() {
		return a.Command == b.Command
	}
	return a.StartedAt.Sub(b.StartedAt).Abs() <= time.Second
}

func diffProcess(r model.Result) DiffProcess {
	return DiffProcess{
		PID:       r.Process.PID,
		Command:   r.Process.Command,
		Cmdline:   r.Process.Cmdline,
		User:      r.Process.User,
		StartedAt: r.Process.StartedAt,
		Source:    DiffSource{Type: r.Source.Type, Name: groupName(r)},
		Listeners: listeners(r.Process.Sockets),
		Warnings:  r.Warnings,
	}
}

// change is what changed in a process from b to a; changed is false when
// nothing did.
func change(b, a model.Result) (c ProcessChange, changed bool) {
	before, after := diffProcess(b), diffProcess(a)
	c = ProcessChange{
		DiffProcess:      after,
		ListenersAdded:   missing(after.Listeners, before.Listeners),
		ListenersRemoved: missing(before.Listeners, after.Listeners),
		WarningsAdded:    missing(after.Warnings, before.Warnings),
		WarningsRemoved:  missing(before.Warnings, after.Warnings),
	}
	if before.Source != after.Source {
		c.SourceBefore = &before.Source
	}
	changed = c.SourceBefore != nil || len(c.ListenersAdded)+len(c.ListenersRemoved)+len(c.WarningsAdded)+len(c.WarningsRemoved) > 0
	return c, changed
}

// listeners lists a process's listening sockets once each, in order.
func listeners(sockets []model.Socket) []Listener {
	var out []Listener
	for _, s := range sockets {
		if l := (Listener{s.Protocol, s.Address, s.Port}); s.Listening() && !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	slices.SortFunc(out, func(a, b Listener) int {
		return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.Protocol, b.Protocol), cmp.Compare(a.Address, b.Address))
	})
	return out
}

// missing is what of a isn't in b, in a's order.
func missing[T comparable](a, b []T) []T {
	var out []T
	for _, v := range a {
		if !slices.Contains(b, v) {
			out = append(out, v)
		}
	}
	return out
}
