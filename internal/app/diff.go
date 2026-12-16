//go:build linux || darwin || freebsd || windows

package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"time"

	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff <before.json> <after.json>",
	Short: "Compare two witr all --json snapshots",
	Long: "witr diff compares two snapshots taken with witr all --json: the processes new in the second, those gone from it, " +
		"and those in both whose source, listening sockets or warnings changed. A process is the same one in both when its PID " +
		"and start time match. Either file may be - for standard input. It exits 0 when nothing changed and 1 when something did, " +
		"so a script or CI job can stop on a change.",
	Args:    cobra.ExactArgs(2),
	Example: diffExamples,
	RunE:    runDiff,
}

const diffExamples = `
  # What an install step started, and what it left listening
  witr all --json > before.json
  ./install.sh
  witr all --json > after.json
  witr diff before.json after.json

  # Only the listeners: new ones, and processes that stopped listening (Gone)
  witr all --listening --json > before.json
  witr all --listening --json | witr diff before.json -

  # The same as JSON, for scripts
  witr diff before.json after.json --json
`

func init() {
	diffCmd.Flags().Bool("json", false, "show result as JSON")
	diffCmd.Flags().Bool("no-color", false, "disable colorized output")
	rootCmd.AddCommand(diffCmd)
}

// snapshotFile is what witr diff reads of a witr all --json document.
// Processes is a pointer so a document without it (--summary) is told apart
// from a snapshot that matched nothing.
type snapshotFile struct {
	CapturedAt time.Time
	Hostname   string
	Version    string
	Total      int
	Filters    *model.SnapshotFilters
	Processes  *[]model.Result
}

// maxSnapshotSize bounds what witr diff reads of a file: a busy machine's
// verbose snapshot is tens of megabytes.
const maxSnapshotSize = 1 << 30

func runDiff(cmd *cobra.Command, args []string) error {
	flags := appFlags{json: boolFlag(cmd, "json"), noColor: boolFlag(cmd, "no-color")}
	var snaps [2]snapshotFile
	for i, name := range args {
		s, err := readSnapshot(name, cmd.InOrStdin())
		if err != nil {
			return withExitCode(ExitInvalidInput, err)
		}
		snaps[i] = s
	}
	before, after := snaps[0], snaps[1]
	d := snapshot.Compare(*before.Processes, *after.Processes)
	notes := diffNotes(before, after)
	side := func(name string, s snapshotFile) output.DiffSide {
		return output.DiffSide{File: name, CapturedAt: s.CapturedAt, Hostname: s.Hostname, Version: s.Version, Total: s.Total}
	}

	out := cmd.OutOrStdout()
	if flags.json {
		s, err := output.DiffToJSON(side(args[0], before), side(args[1], after), d, notes)
		if err != nil {
			return withExitCode(ExitInternalError, err)
		}
		fmt.Fprintln(out, s)
	} else {
		output.RenderDiff(out, side(args[0], before), side(args[1], after), d, notes, useColor(flags, out))
	}
	if d.Empty() {
		return nil
	}
	cmd.SilenceErrors = true
	return withExitCode(ExitWarnings, errors.New("the snapshots differ"))
}

// readSnapshot reads a witr all --json document from the file name, or from
// stdin for "-". It has to hold full reports, the only ones with each
// process's source, sockets and warnings.
func readSnapshot(name string, stdin io.Reader) (snapshotFile, error) {
	var r io.Reader = stdin
	if name != "-" {
		f, err := os.Open(name)
		if err != nil {
			return snapshotFile{}, err
		}
		defer f.Close()
		r = f
	}
	var s snapshotFile
	dec := json.NewDecoder(io.LimitReader(r, maxSnapshotSize))
	notFull := fmt.Errorf("%s: not a witr all --json snapshot of full reports (take it without --short, --tree, --warnings, --env or --summary)", name)
	if err := dec.Decode(&s); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return snapshotFile{}, notFull
		}
		return snapshotFile{}, fmt.Errorf("%s: not a witr all --json snapshot: %w", name, err)
	}
	if s.Processes == nil || s.CapturedAt.IsZero() {
		return snapshotFile{}, notFull
	}
	for _, p := range *s.Processes {
		// --short and --tree entries have no Process object.
		if p.Process.PID == 0 && p.Process.Command == "" {
			return snapshotFile{}, notFull
		}
	}
	return s, nil
}

// diffNotes says why the two snapshots may differ for reasons of their own:
// taken on other hosts, with other filters, or in the reverse order.
func diffNotes(before, after snapshotFile) []string {
	var notes []string
	if before.Hostname != after.Hostname {
		notes = append(notes, fmt.Sprintf("The snapshots are of different hosts (%s and %s)", before.Hostname, after.Hostname))
	}
	// --since is recorded as the time it resolved to, which a duration moves.
	bf, af := filtersWithoutSince(before.Filters), filtersWithoutSince(after.Filters)
	if !reflect.DeepEqual(bf, af) {
		notes = append(notes, "The snapshots were taken with different filters: a process may be new or gone only because of them")
	}
	if after.CapturedAt.Before(before.CapturedAt) {
		notes = append(notes, "The second snapshot was taken before the first: New and Gone are the other way round")
	}
	return notes
}

func filtersWithoutSince(f *model.SnapshotFilters) model.SnapshotFilters {
	if f == nil {
		return model.SnapshotFilters{}
	}
	c := *f
	c.Since = time.Time{}
	return c
}
