package storage

import (
	"encoding/json"
	"log"
	"maps"
	"strings"
	"time"
)

// LocalJob is private to the database. Its payload is never an Apex field.
type LocalJob struct {
	Key, Class, Kind              string
	ID, ClassID, Creator, Trigger ID
	Due                           time.Time
	Payload                       string
	TriggerOnly                   bool   `json:",omitempty"`
	BatchSize                     int    `json:",omitempty"`
	Declarations, SourceAPI       string `json:",omitempty"`
	AssumeDeployedPermissionSets  bool   `json:",omitempty"`
}

const localJobPrefix = "localJob.v1."

func (o *OrgState) SetLocalJobClock(clock func() time.Time) { o.localJobClock = clock }

func (o *OrgState) LocalJobTime() (time.Time, bool) {
	if o == nil || o.localJobClock == nil {
		return time.Time{}, false
	}
	return o.localJobClock().UTC(), true
}

func (o *OrgState) SameLocalJobs(other *OrgState) bool {
	if o.localClaim != other.localClaim || !maps.Equal(o.localJobs, other.localJobs) {
		return false
	}
	// A pause or resume changes only the trigger, not the saved payload.
	for _, job := range o.localJobs {
		if o.localJobReady(job) != other.localJobReady(job) {
			return false
		}
	}
	return true
}

func (o *OrgState) LocalJobCount() int      { return len(o.localJobs) }
func (o *OrgState) LocalJob(id ID) LocalJob { return o.localJobs[id] }

func (o *OrgState) HasLocalJobFrom(id ID) bool {
	for _, job := range o.localJobs {
		if IDsEqual(job.Creator, id) {
			return true
		}
	}
	return false
}

// LocalJobsSince counts the waiting jobs that before does not have.
func (o *OrgState) LocalJobsSince(before *OrgState) (added int) {
	for id := range o.localJobs {
		if _, waited := before.localJobs[id]; !waited {
			added++
		}
	}
	return added
}

// SetLocalJob copies the map so rollback snapshots keep their queue.
func (o *OrgState) SetLocalJob(id ID, job LocalJob) {
	jobs := maps.Clone(o.localJobs)
	if job == (LocalJob{}) {
		delete(jobs, id)
	} else {
		if jobs == nil {
			jobs = make(map[ID]LocalJob)
		}
		jobs[id] = job
	}
	o.localJobs = jobs
}

// RestoreLocalJobs carries pending work with the records copied during a schema refresh.
func (o *OrgState) RestoreLocalJobs(saved *OrgState) {
	o.localJobs = nil
	o.localClaim = saved.localClaim
	for id, job := range saved.localJobs {
		if o.validLocalJob(id, job) {
			if o.localJobs == nil {
				o.localJobs = make(map[ID]LocalJob)
			}
			o.localJobs[id] = job
		}
	}
}

func (o *OrgState) DueLocalJob(now time.Time) ID {
	return o.dueLocalJob(now, false)
}

// DueStandaloneJob skips callbacks whose source needs a project.
func (o *OrgState) DueStandaloneJob(now time.Time) ID {
	return o.dueLocalJob(now, true)
}

func (o *OrgState) hasStoredClass(class string) bool {
	outer, _, _ := strings.Cut(class, ".")
	for _, record := range o.Metadata.ToolingRecords {
		// A deployment saves its classes as metadata.
		if (record.Object == "ApexClass" || record.Object == "Metadata.ApexClass") && strings.EqualFold(record.Name, outer) {
			return true
		}
	}
	return false
}

func (o *OrgState) dueLocalJob(now time.Time, standalone bool) ID {
	var next ID
	for id, job := range o.localJobs {
		if job.Due.After(now) || !o.localJobReady(job) {
			continue
		}
		if standalone && job.Declarations == "" && !o.hasStoredClass(job.Class) {
			continue
		}
		if next == "" || job.Due.Before(o.localJobs[next].Due) || job.Due.Equal(o.localJobs[next].Due) && id < next {
			next = id
		}
	}
	return next
}

// A pending batch has a trigger but no AsyncApexJob until delivery.
func (o *OrgState) PendingBatchForTrigger(id ID) LocalJob {
	for _, job := range o.localJobs {
		if job.TriggerOnly && IDsEqual(job.Trigger, id) {
			return job
		}
	}
	return LocalJob{}
}

func (job LocalJob) catalogRow() (string, ID) {
	if job.TriggerOnly {
		return "CronTrigger", job.Trigger
	}
	return "AsyncApexJob", job.ID
}

// The key lives on the SQLite row, outside the fields Apex and fixtures see.
// Rewriting that row with an older client loses the key.
type sqliteJobRow struct {
	Record
	Key string `json:"localJobKey"`
}

func (o *OrgState) sqliteRecordValue(record Record) any {
	if record.Object == "CronTrigger" {
		if job := o.PendingBatchForTrigger(record.ID); job.TriggerOnly && job.matches(record) {
			return sqliteJobRow{record, job.Key}
		}
	}
	if record.Object == "AsyncApexJob" {
		if o.localClaim != nil && o.localClaim.matches(record) {
			return sqliteJobRow{record, o.localClaim.Owner}
		}
		if job, ok := o.localJobs[record.ID]; ok && job.matches(record) {
			return sqliteJobRow{record, job.Key}
		}
	}
	return record
}

func (job LocalJob) matches(row Record) bool {
	if job.TriggerOnly {
		due, err := time.Parse(time.RFC3339, row.Fields["NextFireTime"].String)
		return job.Kind == "ScheduledBatch" && job.Key != "" && job.Class != "" && job.Trigger == row.ID &&
			row.Object == "CronTrigger" && !row.System.IsDeleted && row.System.CreatedByID == job.Creator &&
			row.Fields["OwnerId"].ID == job.Creator && row.Fields["CronExpression"].String == "SimpleTrigger" &&
			err == nil && due.Equal(job.Due.Truncate(time.Second))
	}
	// A schedule uses the submitter’s time zone. The catalog has second precision.
	kind := job.Kind
	if kind == "ScheduledBatch" {
		kind = "BatchApex"
	}
	due, err := time.Parse(time.RFC3339, row.Fields["NotBefore"].String)
	return err == nil && due.Equal(job.Due.Truncate(time.Second)) && job.Key != "" && job.ID == row.ID && row.Object == "AsyncApexJob" &&
		!row.System.IsDeleted && row.Fields["Status"].String == "Queued" &&
		job.Creator == row.System.CreatedByID && job.Class != "" && job.Class == row.Fields["ApexClassName"].String &&
		job.ClassID == row.Fields["ApexClassId"].ID && kind == row.Fields["JobType"].String &&
		job.Trigger == row.Fields["CronTriggerId"].ID
}

func (job LocalJob) matchesJSON(raw []byte) bool {
	var row sqliteJobRow
	return json.Unmarshal(raw, &row) == nil && row.Key == job.Key && job.matches(row.Record) &&
		(!job.TriggerOnly || row.Fields["State"].String == "WAITING")
}

// Paused triggers still own their callbacks, but cannot take a lease.
func (o *OrgState) localJobReady(job LocalJob) bool {
	if job.Trigger == "" {
		return true
	}
	trigger := o.Objects["CronTrigger"].Records[job.Trigger]
	return !trigger.System.IsDeleted && trigger.Fields["State"].String == "WAITING"
}

func (o *OrgState) validLocalJob(id ID, job LocalJob) bool {
	object, key := job.catalogRow()
	if _, exists := o.Objects["AsyncApexJob"].Records[id]; job.TriggerOnly && exists {
		return false
	}
	if job.ID != id || !job.matches(o.Objects[object].Records[key]) {
		return false
	}
	if job.Kind == "ScheduledApex" || job.Kind == "ScheduledBatch" {
		trigger := o.Objects["CronTrigger"].Records[job.Trigger]
		state := trigger.Fields["State"].String
		return job.Trigger != "" && !trigger.System.IsDeleted && (state == "WAITING" || state == "PAUSED")
	}
	return job.Kind == "Queueable" && job.Trigger == ""
}

func (o *OrgState) forgetReplacedJob(object string, id ID) {
	if c := o.localClaim; c != nil && (object == "AsyncApexJob" && id == c.ID || object == "CronTrigger" && id == c.Trigger) {
		o.localClaim = nil
	}
	if len(o.localJobs) == 0 {
		return
	}
	switch object {
	case "AsyncApexJob":
		if _, ok := o.localJobs[id]; ok {
			o.SetLocalJob(id, LocalJob{})
		}
	case "CronTrigger":
		for key, job := range o.localJobs {
			if job.Trigger == id {
				o.SetLocalJob(key, LocalJob{})
			}
		}
	}
}

func (o *OrgState) pruneLocalJobs(keys map[ID]string) {
	dropped := 0
	for id, job := range o.localJobs {
		_, key := job.catalogRow()
		if keys[key] != job.Key || !o.validLocalJob(id, job) {
			delete(o.localJobs, id)
			dropped++
		}
	}
	if dropped != 0 {
		log.Printf("Dropped %d delayed job payloads because their saved rows no longer match.", dropped)
	}
}
