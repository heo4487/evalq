package main

import (
	"container/heap"
	"fmt"
	"sort"
	"time"
)

// State describes the lifecycle stage of a queued evaluation job.
type State string

const (
	StateQueued  State = "queued"
	StateRunning State = "running"
	StateDone    State = "done"
	StateFailed  State = "failed"
)

// Job is one evaluation case waiting to be dispatched.
type Job struct {
	ID         string
	Case       string
	Priority   int
	State      State
	Attempts   int
	EnqueuedAt time.Time
	FinishedAt time.Time
	index      int
}

// jobHeap keeps the highest priority job at the root. Equal priorities are
// ordered by enqueue time and then by id so dispatch stays deterministic.
type jobHeap []*Job

func (h jobHeap) Len() int { return len(h) }

func (h jobHeap) Less(i, j int) bool {
	if h[i].Priority != h[j].Priority {
		return h[i].Priority > h[j].Priority
	}
	if !h[i].EnqueuedAt.Equal(h[j].EnqueuedAt) {
		return h[i].EnqueuedAt.Before(h[j].EnqueuedAt)
	}
	return h[i].ID < h[j].ID
}

func (h jobHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *jobHeap) Push(value any) {
	job := value.(*Job)
	job.index = len(*h)
	*h = append(*h, job)
}

func (h *jobHeap) Pop() any {
	old := *h
	n := len(old)
	job := old[n-1]
	old[n-1] = nil
	job.index = -1
	*h = old[:n-1]
	return job
}

// Queue tracks pending jobs and the counters used for throughput reports.
type Queue struct {
	pending   jobHeap
	completed int
	failed    int
	firstDone time.Time
	lastDone  time.Time
}

// NewQueue returns an empty queue ready for use.
func NewQueue() *Queue {
	q := &Queue{}
	heap.Init(&q.pending)
	return q
}

// Enqueue inserts a job with the given priority.
func (q *Queue) Enqueue(id, name string, priority int, now time.Time) *Job {
	job := &Job{ID: id, Case: name, Priority: priority, State: StateQueued, EnqueuedAt: now}
	heap.Push(&q.pending, job)
	return job
}

// Next removes and returns the job that should run next.
func (q *Queue) Next() (*Job, bool) {
	if len(q.pending) == 0 {
		return nil, false
	}
	job := heap.Pop(&q.pending).(*Job)
	job.State = StateRunning
	return job, true
}

// Complete records a finished job and updates the throughput counters.
func (q *Queue) Complete(job *Job, failed bool, now time.Time) {
	job.FinishedAt = now
	if failed {
		job.State = StateFailed
		q.failed++
	} else {
		job.State = StateDone
		q.completed++
	}
	if q.firstDone.IsZero() {
		q.firstDone = now
	}
	q.lastDone = now
}

// Pending reports how many jobs are still waiting.
func (q *Queue) Pending() int { return len(q.pending) }

// Throughput reports completed jobs per second across the observed window.
func (q *Queue) Throughput() float64 {
	if q.firstDone.IsZero() || !q.lastDone.After(q.firstDone) {
		return 0
	}
	span := q.lastDone.Sub(q.firstDone).Seconds()
	if span <= 0 {
		return 0
	}
	return float64(q.completed) / span
}

// Snapshot lists pending jobs in dispatch order without mutating the queue.
func (q *Queue) Snapshot() []*Job {
	out := make([]*Job, len(q.pending))
	copy(out, q.pending)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].EnqueuedAt.Before(out[j].EnqueuedAt)
	})
	return out
}

// Summary renders one line of queue statistics.
func (q *Queue) Summary() string {
	return fmt.Sprintf("pending=%d done=%d failed=%d rate=%.2f/s", q.Pending(), q.completed, q.failed, q.Throughput())
}
