package server

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// StartLocalJobs owns one timer across replacements. Stop it before Close.
func (h *RestartingServer) StartLocalJobs() func() {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		timer := time.NewTimer(0)
		defer timer.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-timer.C:
				ran, err := h.RunDueJob(now)
				if err != nil {
					log.Printf("local job: %v", err)
				}
				if ran {
					timer.Reset(0)
				} else {
					timer.Reset(time.Second)
				}
			}
		}
	}()
	return func() { close(stop); <-done }
}

// RunDueJob admits a single callback as a writer on the current generation.
func (h *RestartingServer) RunDueJob(now time.Time) (bool, error) {
	for attempt := 0; attempt < 3; attempt++ {
		ran, err := h.runDueJob(now)
		if ran || !errors.Is(err, storage.ErrSQLiteSnapshotStale) && !errors.Is(err, storage.ErrSQLiteWriteConflict) {
			return ran, err
		}
		// No Apex has run. Reenter the writer path on a fresh generation.
	}
	return false, storage.ErrSQLiteSnapshotStale
}

func (h *RestartingServer) runDueJob(now time.Time) (bool, error) {
	s, busy := h.acquire(true)
	if s == nil {
		return false, nil
	}
	defer h.release(s)
	if busy {
		return false, nil
	}
	defer h.endWrite()
	s.mu.Lock()
	defer s.mu.Unlock()
	store, ok := s.Store.(*storage.SQLiteStore)
	if !ok {
		return false, nil
	}
	if busy, err := store.CheckLocalJobLease(s.Org, now); busy || err != nil {
		return false, err
	}
	id := s.Org.DueLocalJob(now)
	if id == "" {
		return false, nil
	}
	source := s.localJobSource(store)
	if source != nil && source.Index == nil {
		id = s.Org.DueStandaloneJob(now)
		if id != "" && len(s.toolingSources) != 0 {
			// Only classes saved in the database belong to this worker.
			source.toolingSources = s.toolingSources
			source.toolingSourceErr = s.toolingSourceErr
			for _, path := range s.Source.Project.ApexFiles {
				if s.toolingSources[path] {
					source.Source.Project.ApexFiles = append(source.Source.Project.ApexFiles, path)
				}
			}
			if s.Index != nil && len(source.Source.Project.ApexFiles) == len(s.Source.Project.ApexFiles) {
				source.Index, source.runtime, source.runtimeErr = s.Index, s.runtime, s.runtimeErr
			} else {
				source.installSavedToolingRuntime(typesys.Index{})
			}
		}
	}
	if source == nil || id == "" {
		return false, errors.New("delayed jobs need the project bound to this database; jobs left waiting")
	}
	job := s.Org.LocalJob(id)
	working := s.Org.CloneCopyOnWrite()
	machine, err := source.visualforceRuntimeForOrg(&working)
	if err != nil {
		return false, err
	}
	machine.StageLocalJob(job, now)
	claimed := working
	working = claimed.CloneCopyOnWrite()
	processID := s.restoreJobSubscriber(&working, job.Creator)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if s.LimitCaps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(s.LimitCaps)
	}
	visualforce.SetVMRenderEnvironment(machine, source.Source.Project)
	defer visualforce.ClearVMRenderEnvironment(machine)
	ready, invalid := source.prepareLocalJob(machine, job)
	if invalid != nil {
		claimed.RejectLocalJob(id, now, invalid.Error())
	}
	if err := store.ClaimLocalJob(*s.Org, claimed, id, s.unsavedRecords); err != nil {
		return false, err
	}
	s.publishOrg(claimed)
	if invalid != nil {
		return true, nil
	}

	err = withJobLease(store, job.Key, func() error { return machine.RunLocalJob(ready, now) })
	message := "Delayed job execution failed before its changes could be saved."
	if err == nil {
		if processID != "" {
			users, _ := storage.EnsureMutableObjectRecords(&working, "User")
			users.DeleteRecord(processID)
			working.Objects["User"] = *users
		}
		err = s.commitOrgWithPersistence(working, func(org storage.OrgState) error {
			return store.FinishLocalJob(*s.Org, org, s.unsavedRecords, job.Key)
		})
		message = "Could not save the delayed job's changes. The job was not retried."
		if errors.Is(err, storage.ErrSQLiteWriteConflict) {
			message = "Another writer changed the same records. The delayed job was not retried."
		}
	}
	if err != nil {
		return true, errors.Join(err, store.FailLocalJob(s.Org, job.Key, now, message))
	}
	return true, nil
}

// removeSeededProcessUser drops the untouched platform seed from the server's
// org and keeps the row for the local worker.
func removeSeededProcessUser(org *storage.OrgState) map[storage.ID]storage.Record {
	if org == nil {
		return nil
	}
	var seeds map[storage.ID]storage.Record
	for id, record := range org.Objects["User"].Records {
		if kind, _ := record.GetField("UserType"); strings.EqualFold(kind.String, "AutomatedProcess") {
			if seeds == nil {
				seeds = make(map[storage.ID]storage.Record)
			}
			seeds[id] = record
		}
	}
	if !storage.RemoveSeededAutomatedProcessUser(org) {
		return nil
	}
	for id := range org.Objects["User"].Records {
		delete(seeds, id)
	}
	return seeds
}

// A delayed job can publish events even when its submitter is an ordinary user.
// NATIVE batch_event_async/org.tsv:18,98,1458 istest 62.0,67.0,68.0
func (s *Server) restoreJobSubscriber(org *storage.OrgState, creator storage.ID) storage.ID {
	_, actor, found := storage.LookupRecordByID(s.processUsers, creator)
	if !found {
		actor = s.eventSubscriber(org)
	}
	return restoreProcessUser(org, actor)
}

// A full save may have left only the Tooling projection available.
// NATIVE g2p_events/org.tsv:192,210 anonymous 50.0,68.0
func (s *Server) eventSubscriber(org *storage.OrgState) storage.Record {
	projected := projectedEventSubscriber(org.Objects["User"])
	if _, stored, ok := storage.LookupRecordByID(s.processUsers, projected.ID); ok {
		return stored
	}
	return projected
}

func restoreProcessUser(org *storage.OrgState, actor storage.Record) storage.ID {
	if actor.ID == "" || actor.System.IsDeleted {
		return ""
	}
	if _, _, present := storage.LookupRecordByID(org.Objects["User"].Records, actor.ID); present {
		return ""
	}
	users, _ := storage.EnsureMutableObjectRecords(org, "User")
	if users == nil {
		return ""
	}
	users.PutRecord(actor.ID, actor.Clone())
	org.Objects["User"] = *users
	return actor.ID
}

func (s *Server) withJobSubmitters(org storage.OrgState) storage.OrgState {
	if org.LocalJobCount() == 0 {
		return org
	}
	org = org.CloneCopyOnWrite()
	for id, actor := range s.processUsers {
		if org.HasLocalJobFrom(id) {
			restoreProcessUser(&org, actor)
		}
	}
	if actor := s.eventSubscriber(&org); actor.ID != "" && org.HasLocalJobFrom(actor.ID) {
		restoreProcessUser(&org, actor)
	}
	return org
}

func (s *Server) prepareLocalJob(machine *vm.VM, job storage.LocalJob) (vm.AsyncJob, error) {
	if job.AssumeDeployedPermissionSets {
		// Use the submitting command's field policy with the current grants.
		machine.SetAssumeDeployedPermissionSets(true)
		machine.SetDeployedFieldGrantExclusions(apextest.PermissionSetsWithRecordTypeGrants(machine.Org, s.Source.Project))
	}
	if job.Declarations != "" {
		index := s.anonymousIndex()
		index.Project.SourceAPIVersion = job.SourceAPI
		prepared, err := apextest.PrepareAnonymousSource(job.Declarations, index, job.SourceAPI)
		if err != nil {
			return vm.AsyncJob{}, errors.New("Could not compile the delayed job's anonymous declarations.")
		}
		defer prepared.Close()
		if prepared.RegisterRuntime(machine) != nil || machine.RegisterLocalJobMethods(prepared.Body, prepared.APIVersion) != nil {
			return vm.AsyncJob{}, errors.New("Could not load the delayed job's anonymous declarations.")
		}
	}
	return machine.PrepareLocalJob(job)
}

func withJobLease(store *storage.SQLiteStore, owner string, run func() error) (err error) {
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() {
		ticker := time.NewTicker(storage.LocalJobLeaseDuration / 3)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				done <- nil
				return
			case <-ticker.C:
				if err := store.RenewLocalJob(owner); err != nil {
					done <- err
					return
				}
			}
		}
	}()
	defer func() { close(stop); err = errors.Join(err, <-done) }()
	return run()
}

func (s *Server) localJobSource(store *storage.SQLiteStore) *Server {
	binding, bound, err := store.ProjectBinding()
	if err != nil {
		return nil
	}
	if !bound {
		// Standalone declarations use only the database schema. Do not
		// resolve them against files in the server's working directory.
		return &Server{Org: s.Org}
	}
	if binding.ProjectRoot == "" || s.Index == nil {
		return nil
	}
	root, err := os.Stat(binding.ProjectRoot)
	if err != nil || !root.IsDir() {
		return nil
	}
	for _, path := range []string{s.Source.Project.Root, s.Index.Project.Root} {
		info, err := os.Stat(path)
		if err != nil || !os.SameFile(info, root) {
			return nil
		}
	}
	return s
}

// LocalJobStatus describes the database before its timer starts.
func (h *RestartingServer) LocalJobStatus() (int, bool) {
	s := h.hold()
	if s == nil {
		return 0, false
	}
	defer h.release(s)
	s.mu.RLock()
	defer s.mu.RUnlock()
	store, ok := s.Store.(*storage.SQLiteStore)
	return s.Org.LocalJobCount(), ok && s.localJobSource(store) != nil
}
