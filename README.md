# evalq

Evaluation runs usually queue faster than a single worker can drain them, and
the ordering decisions end up buried inside scheduler internals. This
repository keeps that ordering explicit: a small Go CLI reads cases from an
ini-style file, pushes them onto a priority queue, and reports throughput
after a dry run.

## Behaviour

- Cases are read with `bufio.Scanner`, one per line, with a 1 MiB line cap.
- Blank lines, `[section]` headers and text after `#` are skipped.
- On `name = value` lines only `name` is queued; the value is treated as a label.
- Dispatch is highest priority first, ties broken by enqueue time, then job id.
- `--limit N` stops reading after N cases; `--prefix` controls the job id stem.
- `report` drains a simulated queue and prints pending/done/failed and jobs per second.

## Usage

```
$ cat cases.ini
# smoke set
arithmetic = add two integers
retrieval
[safety]
refusal = decline harmful request

$ go run . add cases.ini --prio 5
queued 3 cases at priority 5
case-001  p=5  arithmetic
case-002  p=5  retrieval
case-003  p=5  refusal

$ go run . report cases.ini --prio 5 --limit 2
pending=0 done=2 failed=0 rate=13.33/s
```

## Known limits

- The queue lives in memory; nothing is persisted between runs.
- `report` never executes a case, it only simulates dispatch timing.
- Throughput is measured between the first and last completion, so a single
  completed job reports `0.00/s`.
- Priorities are a single integer; there is no aging or starvation guard.

## Tests

```
go vet ./...
go test ./...
```
