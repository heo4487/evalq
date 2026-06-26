package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const usageText = `evalq queues evaluation jobs with priorities and reports throughput.

usage:
  evalq add <cases.ini> [--prio N] [--limit N] [--prefix ID]
  evalq report <cases.ini> [--prio N] [--limit N] [--prefix ID]

The cases file is read line by line. Blank lines, [sections] and text after
'#' are ignored; for "name = value" lines only the name is kept.`

// readCases streams case names from an ini-style file.
func readCases(path string, limit int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cases []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" || strings.HasPrefix(line, "[") {
			continue
		}
		if idx := strings.IndexByte(line, '='); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		cases = append(cases, line)
		if limit > 0 && len(cases) >= limit {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cases, nil
}

// splitArgs accepts flags before or after the cases path so both
// `evalq add --prio 5 cases.ini` and `evalq add cases.ini --prio 5` work.
func splitArgs(args []string) ([]string, []string) {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positional = append(positional, arg)
			continue
		}
		flags = append(flags, arg)
		if strings.Contains(arg, "=") {
			continue
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			flags = append(flags, args[i+1])
			i++
		}
	}
	return flags, positional
}

// enqueueCases assigns stable ids and pushes every case onto the queue.
func enqueueCases(q *Queue, cases []string, prefix string, priority int, now time.Time) {
	for i, name := range cases {
		id := fmt.Sprintf("%s-%03d", prefix, i+1)
		q.Enqueue(id, name, priority, now.Add(time.Duration(i)*time.Millisecond))
	}
}

// drain simulates dispatch so report can show throughput without a runner.
func drain(q *Queue, start time.Time) {
	offset := time.Duration(0)
	for {
		job, ok := q.Next()
		if !ok {
			return
		}
		offset += 150 * time.Millisecond
		q.Complete(job, false, start.Add(offset))
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usageText)
		os.Exit(2)
	}
	command := os.Args[1]
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	priority := flags.Int("prio", 0, "priority assigned to every queued case")
	limit := flags.Int("limit", 0, "maximum number of cases to read (0 means all)")
	prefix := flags.String("prefix", "case", "job id prefix")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), usageText)
		flags.PrintDefaults()
	}
	flagArgs, positional := splitArgs(os.Args[2:])
	if err := flags.Parse(flagArgs); err != nil {
		os.Exit(2)
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "expected exactly one cases file")
		os.Exit(2)
	}

	cases, err := readCases(positional[0], *limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read cases: %v\n", err)
		os.Exit(1)
	}
	if len(cases) == 0 {
		fmt.Fprintln(os.Stderr, "no cases found")
		os.Exit(1)
	}

	q := NewQueue()
	now := time.Now()
	enqueueCases(q, cases, *prefix, *priority, now)

	switch command {
	case "add":
		fmt.Printf("queued %d cases at priority %d\n", q.Pending(), *priority)
		for _, job := range q.Snapshot() {
			fmt.Printf("%s  p=%d  %s\n", job.ID, job.Priority, job.Case)
		}
	case "report":
		drain(q, now)
		fmt.Println(q.Summary())
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", command)
		os.Exit(2)
	}
}
