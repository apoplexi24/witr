## witr diff

Compare two witr all --json snapshots

### Synopsis

witr diff compares two snapshots taken with witr all --json: the processes new in the second, those gone from it, and those in both whose source, listening sockets or warnings changed. A process is the same one in both when its PID and start time match. Either file may be - for standard input. It exits 0 when nothing changed and 1 when something did, so a script or CI job can stop on a change.

```
witr diff <before.json> <after.json> [flags]
```

### Examples

```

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

```

### Options

```
  -h, --help       help for diff
      --json       show result as JSON
      --no-color   disable colorized output
```

### SEE ALSO

* [witr](witr.md)	 - Why is this running?


### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Same: the snapshots don't differ |
| 1 | Different: a process is new, gone or changed |
| 4 | Invalid input: bad arguments, or a file that can't be read or isn't a full witr all --json snapshot |
| 5 | Internal error: an unexpected failure occurred |

Changed means a process's source, listening sockets or warnings changed; CPU, memory and connections don't count.
