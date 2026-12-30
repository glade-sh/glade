package server

import (
	"cmp"
	"container/heap"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// A server that starts again because another process saved keeps what a client
// still holds and what no changed row or source file is part of: query cursors,
// Bulk API jobs and their results, metadata deploy and retrieve results, the
// debug logs of jobs, and the pages of the database manager.
// All of that ends if the other process replaced the org: an old ID can then
// name another record, and the results belong to the earlier org.
// Access tokens end, as they did before. A Visualforce form holds values of
// the old database, so posting it is refused with errViewStateBeforeRestart.

var errViewStateBeforeRestart = errors.New("this page was opened before another process changed the database. Nothing was saved. Reload the page and enter the change again")

// Finished results have no deadline. Each restart keeps the newest of them, so
// that they do not add up while other processes save. A job that still takes
// batches is not a result and always stays.
const (
	maxCarriedJobs        = 32
	maxCarriedJobRows     = 100_000
	maxCarriedBatches     = 10_000
	maxEarlierCursorRange = 1024
)

// issuedCursors are the query cursors that a replaced server handed out.
type issuedCursors struct {
	generation uint64
	last       int
}

// carryState copies from old to next. The caller holds both server locks. The
// containers are copied because a request still waiting on old can change its.
func carryState(old, next *Server) {
	next.earlierCursors = old.earlierCursors
	if old.nextQueryID > 0 {
		next.earlierCursors = append([]issuedCursors{{old.generation, old.nextQueryID}}, old.earlierCursors...)
		next.earlierCursors = next.earlierCursors[:min(len(next.earlierCursors), maxEarlierCursorRange)]
	}
	old.visualforceViewStateMu.Lock()
	next.previousViewStateSecret = old.visualforceViewStateSecret
	if len(next.previousViewStateSecret) == 0 {
		next.previousViewStateSecret = old.previousViewStateSecret
	}
	old.visualforceViewStateMu.Unlock()

	if !next.Org.ContinuesOrg(*old.Org) {
		if next.dbGeneration == old.dbGeneration {
			// An older Glade does not count its resets.
			next.dbGeneration = newGeneration()
		}
		return
	}
	next.dbGeneration = old.dbGeneration

	copyInto(&next.queryLocators, old.queryLocators)
	next.queryOrder.active = slices.Clone(old.queryOrder.active)
	next.queryOrder.completed = slices.Clone(old.queryOrder.completed)
	for _, entry := range old.queryOrder.expiries.entries {
		copied := *entry
		heap.Push(&next.queryOrder.expiries, &copied)
	}
	next.scheduleQueryLocatorExpiry()

	next.bulkQueryJobs = newestJobs(old.bulkQueryJobs, maxCarriedJobs, func(job bulkQueryJob) (time.Time, int) {
		return job.created, len(job.records)
	})
	for id, job := range old.bulkIngestJobs {
		job.rows, job.results = slices.Clip(job.rows), slices.Clip(job.results)
		if job.expiry == nil {
			copyInto(&next.bulkIngestJobs, map[string]bulkIngestJob{id: job})
			continue
		}
		job.expiry = nil
		next.saveBulkIngestJobWithExpiry(job, time.Until(job.expiresAt))
	}
	next.bulkV1Jobs = carriedBulkV1Jobs(old.bulkV1Jobs)
	next.metadataJobs = newestJobs(old.metadataJobs, maxCarriedJobs, func(job metadataLocalJob) (time.Time, int) {
		return job.created, len(job.Components)
	})
	next.apexLogs = old.apexLogs
	next.apexLogs.logs = slices.Clone(old.apexLogs.logs)
}

// carriedBulkV1Jobs keeps every job that is still open and the newest closed
// ones. The batch results of all of them share one limit.
func carriedBulkV1Jobs(jobs map[string]bulkV1Job) map[string]bulkV1Job {
	kept, closed := make(map[string]bulkV1Job), make(map[string]bulkV1Job)
	for id, job := range jobs {
		if job.State == "Closed" {
			closed[id] = job
		} else {
			kept[id] = job
		}
	}
	maps.Copy(kept, newestJobs(closed, maxCarriedJobs, func(job bulkV1Job) (time.Time, int) { return job.created, 0 }))
	batches := make(map[string]bulkV1Batch)
	for id, job := range kept {
		for batchID, batch := range job.Batches {
			batches[id+"/"+batchID] = batch
		}
		job.Batches = make(map[string]bulkV1Batch)
		kept[id] = job
	}
	for _, batch := range newestJobs(batches, maxCarriedBatches, func(batch bulkV1Batch) (time.Time, int) {
		return batch.created, len(batch.Results)
	}) {
		kept[batch.JobID].Batches[batch.ID] = batch
	}
	return kept
}

// newestJobs returns the newest jobs within both limits. The newest one always
// stays: its client may be reading the result.
func newestJobs[J any](jobs map[string]J, limit int, measure func(J) (created time.Time, rows int)) map[string]J {
	type entry struct {
		id      string
		created time.Time
		rows    int
	}
	entries := make([]entry, 0, len(jobs))
	for id, job := range jobs {
		created, rows := measure(job)
		entries = append(entries, entry{id, created, rows})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(b.created.Compare(a.created), strings.Compare(b.id, a.id))
	})
	var kept map[string]J
	total := 0
	for i, entry := range entries {
		total += entry.rows
		if i > 0 && (i >= limit || total > maxCarriedJobRows) {
			break
		}
		copyInto(&kept, map[string]J{entry.id: jobs[entry.id]})
	}
	return kept
}

func copyInto[M ~map[K]V, K comparable, V any](dst *M, src M) {
	if len(src) == 0 {
		return
	}
	if *dst == nil {
		*dst = make(M, len(src))
	}
	maps.Copy(*dst, src)
}

// openedBeforeRestart reports a view state that the replaced server issued.
func (s *Server) openedBeforeRestart(encoded string) bool {
	if len(s.previousViewStateSecret) == 0 {
		return false
	}
	_, err := visualforce.DecodeViewState(encoded, s.previousViewStateSecret)
	return err == nil
}

// databaseGeneration names the org for the pages of the database manager. For
// a database file it is the same after the process starts again, so that a
// form left open can still be saved.
// It changes with each reset, and record versions guard everything else.
func databaseGeneration(store any, org *storage.OrgState) uint64 {
	if sqlite, ok := store.(*storage.SQLiteStore); ok && sqlite != nil && org != nil {
		if identity, err := sqlite.OrgIdentity(*org); err == nil && identity != 0 {
			return identity
		}
	}
	return newGeneration()
}
