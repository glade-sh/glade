package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

const localJobLeaseKey = "localJobLease.v1"
const LocalJobLeaseDuration = 30 * time.Second

// The random submission key identifies this one claim. The lease uses real
// time even when the server advances the scheduling clock in a test.
type localJobLease struct {
	Owner       string
	ID, Trigger ID
	Expires     int64
	path        string
}

func readJobLease(q interface{ QueryRow(string, ...any) *sql.Row }) (localJobLease, error) {
	var raw string
	var lease localJobLease
	err := q.QueryRow("select value from org_meta where key=?", localJobLeaseKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return lease, nil
	}
	if err != nil {
		return lease, err
	}
	if json.Unmarshal([]byte(raw), &lease) != nil || lease.Owner == "" || lease.ID == "" {
		return lease, errors.New("invalid delayed job lease")
	}
	// Only the initial deadline is part of the data revision.
	var file string
	if err := q.QueryRow("select file from pragma_database_list where name='main'").Scan(&file); err != nil {
		return lease, err
	}
	if file != "" {
		lease.path = file + ".job-lease"
		raw, err := os.ReadFile(lease.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return lease, err
		}
		if err == nil {
			var renewal localJobLease
			if json.Unmarshal(raw, &renewal) != nil || renewal.Owner == "" {
				return lease, errors.New("invalid delayed job renewal")
			}
			if renewal.Owner == lease.Owner && renewal.ID == lease.ID && renewal.Trigger == lease.Trigger {
				lease.Expires = max(lease.Expires, renewal.Expires)
			}
		}
	}
	return lease, nil
}

func newJobLease(job LocalJob) *localJobLease {
	return &localJobLease{Owner: job.Key, ID: job.ID, Trigger: job.Trigger, Expires: time.Now().Add(LocalJobLeaseDuration).UnixMilli()}
}

func (lease localJobLease) matches(row Record) bool {
	return row.Object == "AsyncApexJob" && row.ID == lease.ID && !row.System.IsDeleted &&
		row.Fields["Status"].String == "Processing" && row.Fields["CronTriggerId"].ID == lease.Trigger
}

func (lease localJobLease) claimedRow(tx *sql.Tx) (Record, bool, error) {
	var raw []byte
	err := tx.QueryRow("select record_json from records where object_name='AsyncApexJob' and id=?", string(lease.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	var row sqliteJobRow
	if err := json.Unmarshal(raw, &row); err != nil {
		return Record{}, false, err
	}
	return row.Record, row.Key == lease.Owner && lease.matches(row.Record), nil
}

// Renew and recover under the same writer lock. A worker waking from sleep
// cannot extend an expired claim or commit after another worker took over.
func liveJobLease(tx *sql.Tx, owner string) (localJobLease, error) {
	lease, err := readJobLease(tx)
	if err != nil {
		return lease, err
	}
	if lease.Owner != owner || owner == "" || lease.Expires <= time.Now().UnixMilli() {
		return lease, ErrSQLiteSnapshotStale
	}
	if _, ok, err := lease.claimedRow(tx); err != nil {
		return lease, err
	} else if !ok {
		return lease, ErrSQLiteSnapshotStale
	}
	return lease, nil
}

func (s *SQLiteStore) RenewLocalJob(owner string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("update org_meta set value=value where 0"); err != nil {
		return err
	}
	lease, err := liveJobLease(tx, owner)
	if err != nil {
		return err
	}
	lease.Expires = time.Now().Add(LocalJobLeaseDuration).UnixMilli()
	raw, err := json.Marshal(lease)
	if err != nil {
		return err
	}
	if lease.path == "" {
		// An in-memory database has no adjacent file.
		if _, err := tx.Exec("update org_meta set value=? where key=?", string(raw), localJobLeaseKey); err != nil {
			return err
		}
		return tx.Commit()
	}
	temp, err := os.CreateTemp(filepath.Dir(lease.path), ".job-lease-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(raw)
	if err := errors.Join(err, temp.Close()); err != nil {
		return err
	}
	return replaceJobLease(temp.Name(), lease.path, os.Rename)
}

// Windows refuses to replace a file while a reader has it open. Readers close
// at once, so a short wait is enough.
func replaceJobLease(from, to string, rename func(string, string) error) error {
	err := rename(from, to)
	for wait := time.Millisecond; err != nil && errors.Is(err, os.ErrPermission) && wait < time.Second; wait *= 2 {
		time.Sleep(wait)
		err = rename(from, to)
	}
	return err
}

// FinishLocalJob releases the lease in the same commit as the callback.
func (s *SQLiteStore) FinishLocalJob(before, after OrgState, unsaved UnsavedRecords, owner string) error {
	return s.saveDelta(before, after, unsaved, owner)
}

func releaseJobLease(tx *sql.Tx, owner string) error {
	if _, err := liveJobLease(tx, owner); err != nil {
		return err
	}
	_, err := tx.Exec("delete from org_meta where key=?", localJobLeaseKey)
	return err
}

// CheckLocalJobLease returns true while another worker owns the database.
// An interrupted callback must never be replayed.
func (s *SQLiteStore) CheckLocalJobLease(org *OrgState, now time.Time) (bool, error) {
	lease, err := readJobLease(s.db)
	if err != nil || lease.Owner == "" {
		return false, err
	}
	if lease.Expires > time.Now().UnixMilli() {
		return true, nil
	}
	return false, s.failClaim(org, lease.Owner, now, "", true)
}

func failLocalJobRow(row *Record, now time.Time, message string) {
	row.Fields["Status"] = StringValue("Failed")
	row.Fields["NumberOfErrors"] = IntegerValue(1)
	row.Fields["ExtendedStatus"] = StringValue(message)
	row.Fields["CompletedDate"] = DateTimeValue(now.UTC().Format(time.RFC3339))
}

// FailLocalJob rereads just the claimed rows under the writer lock. None of
// the failed callback's writes belong in this transaction.
func (s *SQLiteStore) FailLocalJob(org *OrgState, owner string, now time.Time, message string) error {
	return s.failClaim(org, owner, now, message, false)
}

func (s *SQLiteStore) failClaim(org *OrgState, owner string, now time.Time, message string, expired bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("update org_meta set value=value where 0"); err != nil {
		return err
	}
	lease, err := readJobLease(tx)
	if err != nil {
		return err
	}
	if lease.Owner != owner || expired && lease.Expires > time.Now().UnixMilli() {
		return ErrSQLiteSnapshotStale
	}
	if _, err := tx.Exec("delete from org_meta where key=?", localJobLeaseKey); err != nil {
		return err
	}
	if lease.Expires <= time.Now().UnixMilli() {
		message = "The delayed job was interrupted. Check any external effects before resubmitting."
	}
	row, ok, err := lease.claimedRow(tx)
	if err != nil {
		return err
	}
	if !ok {
		if err := tx.Commit(); err != nil {
			return err
		}
		org.localClaim = nil
		return nil
	}
	failLocalJobRow(&row, now, message)
	rows := []Record{row}
	if id := row.Fields["CronTriggerId"].ID; id != "" {
		trigger, ok, err := sqliteDeltaRecord(tx, "CronTrigger", id)
		if err != nil {
			return err
		}
		if ok && trigger.Fields["State"].String == "WAITING" {
			failLocalTrigger(&trigger)
			rows = append(rows, trigger)
		}
	}
	for _, r := range rows {
		raw, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if _, err = tx.Exec("update records set record_json=? where object_name=? and id=?", raw, r.Object, string(r.ID)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	org.localClaim = nil
	for _, r := range rows {
		if table, ok := EnsureMutableObjectRecords(org, r.Object); ok {
			table.PutRecord(r.ID, r)
			org.Objects[r.Object] = *table
		}
	}
	return nil
}

func failLocalTrigger(row *Record) {
	row.Fields["State"] = StringValue("ERROR")
	delete(row.Fields, "NextFireTime")
}

func (org *OrgState) RejectLocalJob(id ID, now time.Time, message string) {
	table, _ := EnsureMutableObjectRecords(org, "AsyncApexJob")
	row := table.Records[id].Clone()
	failLocalJobRow(&row, now, message)
	table.PutRecord(id, row)
	org.Objects[row.Object] = *table
	if trigger := row.Fields["CronTriggerId"].ID; trigger != "" {
		table, _ := EnsureMutableObjectRecords(org, "CronTrigger")
		row := table.Records[trigger].Clone()
		failLocalTrigger(&row)
		table.PutRecord(trigger, row)
		org.Objects["CronTrigger"] = *table
	}
}
