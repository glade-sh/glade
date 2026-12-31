package playground

import (
	"errors"
	"fmt"

	"github.com/glade-sh/glade/internal/storage"
)

// Another process can save to the playground database. Each use of the org
// first asks the connection whether that happened, which reads no records, and
// loads the database again only then.

// errDatabaseChanged refuses to delete records that the user has not seen.
var errDatabaseChanged = errors.New("another process changed the playground database. Nothing was deleted. Open the Database tab under Advanced to see the records. Reset again to delete them")

// errDatabaseHoldsRecords refuses to load an example that nobody asked for.
var errDatabaseHoldsRecords = errors.New("the playground database holds records, so the example was not loaded. Nothing was deleted. Open the Database tab under Advanced to see the records. Restore the example to delete them")

// refresh is called with s.mu held.
func (s *vmOrgStore) refresh() error {
	if s.store == nil {
		return nil
	}
	changed, _, err := s.store.ChangedSinceLoad()
	if err != nil || !changed {
		return err
	}
	org, err := s.store.Reload()
	if err != nil {
		return err
	}
	if len(org.Objects) == 0 {
		org = baselineOrg()
	}
	s.org = org
	s.loads++
	return nil
}

// staleSave refuses a save that another process got ahead of. It is called
// with s.mu held.
func (s *vmOrgStore) staleSave(cause error) error {
	if err := s.refresh(); err != nil {
		return fmt.Errorf("another process changed the playground database %s. Nothing was saved. The change could not be loaded (%v). Restart the playground to go on: %w", s.db, err, cause)
	}
	return fmt.Errorf("another process changed the playground database %s while this ran. Nothing was saved. The playground has loaded the change, so try again: %w", s.db, cause)
}

// refresh loads what another process has saved, and forgets the result of a run
// on the org before that. It is called with r.mu held.
func (r *Runner) refresh() error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if err := r.store.refresh(); err != nil {
		return fmt.Errorf("the playground database %s was changed by another process and could not be loaded again. Restart the playground to go on: %w", r.store.db, err)
	}
	if r.usedLoads != r.store.loads {
		r.usedLoads = r.store.loads
		r.lastOrg, r.lastOrgCacheKey = nil, ""
	}
	return nil
}

// confirmSeen refuses to delete records that another process saved and that the
// user has not looked at. seen is the revision that the page showed the user:
// reading the database alone, as a page does after each run, says nothing. The
// refusal tells the user about the records, so the next attempt goes through.
// It is called with r.mu held, after refresh.
func (r *Runner) confirmSeen(seen uint64) error {
	if r.toldLoads == r.usedLoads || seen == r.usedLoads {
		return nil
	}
	return r.refuseUnseen()
}

// confirmAutomatic is asked for a page that loads its first example as it opens.
// The user has not asked to delete anything, so no record may go, whoever saved
// it and whether or not the playground ran then. The refusal tells the user.
func (r *Runner) confirmAutomatic(uint64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if !holdsRecords(r.store.org) {
		return nil
	}
	r.toldLoads = r.usedLoads
	return errDatabaseHoldsRecords
}

// holdsRecords reports records other than the stock of a new org and the rows
// that stand for source files.
func holdsRecords(org storage.OrgState) bool {
	stock := stockReferenceOrg()
	for name, object := range org.Objects {
		records := object.Records
		if kept, filtered := withoutStockRecords(object, stock.Objects[name]); filtered {
			records = kept
		}
		for _, record := range records {
			if record.MetadataSourceUnit == "" && databaseObjectKind(object.Definition) != "custom_metadata" && !grantsSource(org, name, record) {
				return true
			}
		}
	}
	return false
}

// grantsSource reports the access that a profile has to a class or page of the
// workspace. A run saves it with the source, although it saves no record.
func grantsSource(org storage.OrgState, object string, record storage.Record) bool {
	if object != "SetupEntityAccess" {
		return false
	}
	for _, name := range []string{"ApexClass", "ApexPage"} {
		_, source, ok := storage.LookupRecordByID(org.Objects[name].Records, record.Fields["SetupEntityId"].ID)
		if ok && source.MetadataSourceUnit != "" {
			return true
		}
	}
	return false
}

func (r *Runner) refuseUnseen() error {
	r.toldLoads = r.usedLoads
	return errDatabaseChanged
}

func isStaleSave(err error) bool { return errors.Is(err, storage.ErrSQLiteSnapshotStale) }
