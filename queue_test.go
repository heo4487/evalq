package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDispatchOrder(t *testing.T) {
	q := NewQueue()
	base := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	q.Enqueue("case-001", "low", 1, base)
	q.Enqueue("case-002", "high", 9, base.Add(time.Second))
	q.Enqueue("case-003", "high-later", 9, base.Add(2*time.Second))

	first, ok := q.Next()
	if !ok || first.ID != "case-002" {
		t.Fatalf("expected case-002 first, got %+v", first)
	}
	second, _ := q.Next()
	if second.ID != "case-003" {
		t.Fatalf("expected case-003 second, got %s", second.ID)
	}
	if q.Pending() != 1 {
		t.Fatalf("expected one pending job, got %d", q.Pending())
	}
}

func TestNextEmptyQueue(t *testing.T) {
	q := NewQueue()
	if job, ok := q.Next(); ok || job != nil {
		t.Fatalf("expected an empty queue, got %+v", job)
	}
}

func TestThroughput(t *testing.T) {
	q := NewQueue()
	base := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	q.Enqueue("case-001", "a", 2, base)
	q.Enqueue("case-002", "b", 1, base)
	first, _ := q.Next()
	q.Complete(first, false, base.Add(time.Second))
	second, _ := q.Next()
	q.Complete(second, false, base.Add(3*time.Second))
	if got := q.Throughput(); got < 0.99 || got > 1.01 {
		t.Fatalf("unexpected throughput %f", got)
	}
}

func TestReadCasesScanner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cases.ini")
	body := "# header\n\narithmetic = add two integers\nretrieval\n[safety]\nrefusal = decline # inline\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write cases: %v", err)
	}
	cases, err := readCases(path, 0)
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	want := []string{"arithmetic", "retrieval", "refusal"}
	if len(cases) != len(want) {
		t.Fatalf("expected %d cases, got %v", len(want), cases)
	}
	for i := range want {
		if cases[i] != want[i] {
			t.Fatalf("case %d: want %q got %q", i, want[i], cases[i])
		}
	}
}

func TestReadCasesLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cases.ini")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatalf("write cases: %v", err)
	}
	cases, err := readCases(path, 2)
	if err != nil || len(cases) != 2 {
		t.Fatalf("expected two cases, got %v (err %v)", cases, err)
	}
}
