package snapshot

import (
	"reflect"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A process is matched across snapshots by PID and start time: a reused PID
// is one gone and one new, and a start time read a little differently is
// the same process. Of one in both, only its source, listeners and warnings
// count as changes.
func TestCompare(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	proc := func(pid int, cmd string, start time.Time, src string, warnings []string, sockets ...model.Socket) model.Result {
		return model.Result{
			Process:  model.Process{PID: pid, Command: cmd, StartedAt: start, Sockets: sockets},
			Source:   model.Source{Type: model.SourceSystemd, Name: src},
			Warnings: warnings,
		}
	}
	listen := func(addr string, port int) model.Socket {
		return model.Socket{Protocol: "TCP", Address: addr, Port: port, State: "LISTEN"}
	}
	conn := model.Socket{Protocol: "TCP", Address: "10.0.0.1", Port: 40000, State: "ESTABLISHED", RemoteAddress: "1.1.1.1", RemotePort: 443}

	before := []model.Result{
		proc(10, "nginx", t0, "nginx.service", nil, listen("127.0.0.1", 80)),
		proc(20, "old", t0, "old.service", nil),
		proc(30, "reused", t0, "a.service", nil),
		proc(40, "steady", t0, "s.service", []string{"w"}, listen("0.0.0.0", 22)),
	}
	after := []model.Result{
		proc(10, "nginx", t0.Add(400*time.Millisecond), "nginx.service", []string{"public"}, listen("0.0.0.0", 80), listen("0.0.0.0", 80)),
		proc(30, "reused", t0.Add(time.Hour), "a.service", nil),
		proc(40, "steady", t0, "s.service", []string{"w"}, listen("0.0.0.0", 22), conn),
		proc(50, "new", t0, "new.service", nil, listen("::", 8080)),
	}
	d := Compare(before, after)

	pids := func(ps []DiffProcess) (out []int) {
		for _, p := range ps {
			out = append(out, p.PID)
		}
		return out
	}
	if got := pids(d.New); !reflect.DeepEqual(got, []int{30, 50}) {
		t.Errorf("New = %v, want [30 50]", got)
	}
	if got := pids(d.Gone); !reflect.DeepEqual(got, []int{20, 30}) {
		t.Errorf("Gone = %v, want [20 30]", got)
	}
	if want := []Listener{{"TCP", "::", 8080}}; !reflect.DeepEqual(d.New[1].Listeners, want) {
		t.Errorf("new process's listeners = %v, want %v", d.New[1].Listeners, want)
	}
	if len(d.Changed) != 1 || d.Changed[0].PID != 10 {
		t.Fatalf("Changed = %+v, want nginx (pid 10) alone", d.Changed)
	}
	c := d.Changed[0]
	if want := []Listener{{"TCP", "0.0.0.0", 80}}; !reflect.DeepEqual(c.ListenersAdded, want) {
		t.Errorf("ListenersAdded = %v, want %v", c.ListenersAdded, want)
	}
	if want := []Listener{{"TCP", "127.0.0.1", 80}}; !reflect.DeepEqual(c.ListenersRemoved, want) {
		t.Errorf("ListenersRemoved = %v, want %v", c.ListenersRemoved, want)
	}
	if !reflect.DeepEqual(c.WarningsAdded, []string{"public"}) || c.WarningsRemoved != nil || c.SourceBefore != nil {
		t.Errorf("warnings/source change = %+v", c)
	}

	// A source that changes is reported with what it was.
	moved := []model.Result{proc(40, "steady", t0, "other.service", []string{"w"}, listen("0.0.0.0", 22))}
	d = Compare(before[3:], moved)
	if len(d.Changed) != 1 || d.Changed[0].SourceBefore == nil || d.Changed[0].SourceBefore.Name != "s.service" {
		t.Errorf("source change = %+v", d.Changed)
	}
	if !Compare(before, before).Empty() {
		t.Error("a snapshot differs from itself")
	}
}
