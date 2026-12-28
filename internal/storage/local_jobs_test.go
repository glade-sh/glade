package storage

import (
	"testing"
	"time"
)

func TestLocalJobReplacement(t *testing.T) {
	for _, replace := range []string{"reset", "import", "unrelated"} {
		t.Run(replace, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, "AsyncApexJob")
			id := ID("707000000000001")
			row := Record{Object: "AsyncApexJob", ID: id, Fields: map[string]Value{"Status": StringValue("Queued")}}
			obj := org.Objects[row.Object]
			obj.PutRecord(id, row)
			org.Objects[row.Object] = obj
			org.SetLocalJob(id, LocalJob{Due: time.Now(), Payload: "marker"})
			want := 0
			if replace == "reset" {
				ResetData(&org)
			} else {
				if replace == "unrelated" {
					id = "707000000000002"
					want = 1
				}
				if err := ApplyFixture(&org, Fixture{Objects: []FixtureObject{{Name: row.Object, Records: []FixtureRecord{{ID: id, Fields: row.Fields}}}}}); err != nil {
					t.Fatal(err)
				}
			}
			if org.LocalJobCount() != want {
				t.Errorf("got %d payloads, want %d", org.LocalJobCount(), want)
			}
		})
	}
}

func TestLocalJobSQLiteIdentity(t *testing.T) {
	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	org := NewOrgState()
	EnsureStandardObject(&org, "AsyncApexJob")
	due := time.Now().UTC()
	id := ID("707000000000001")
	job := LocalJob{ID: id, Kind: "Queueable", Class: "Parcel", ClassID: "01p000000000001", Key: "key", Due: due, Payload: "value"}
	org.SetLocalJob(id, job)
	table := org.Objects["AsyncApexJob"]
	table.PutRecord(id, Record{ID: id, Object: "AsyncApexJob", Fields: map[string]Value{
		"Status": StringValue("Queued"), "JobType": StringValue(job.Kind), "ApexClassName": StringValue(job.Class),
		"ApexClassId": IDValue(job.ClassID), "NotBefore": DateTimeValue(due.In(time.FixedZone("west", -7*3600)).Format(time.RFC3339)),
	}})
	org.Objects["AsyncApexJob"] = table
	for _, field := range []string{"unchanged", "$.localJobKey", "$.fields.ApexClassName.string", "$.fields.ApexClassId.id", "$.fields.JobType.string", "$.system.createdById", "$.fields.Status.string"} {
		t.Run(field, func(t *testing.T) {
			if err := db.Save(org); err != nil {
				t.Fatal(err)
			}
			if field == "unchanged" {
				if _, err := db.db.Exec("pragma query_only=on"); err != nil {
					t.Fatal(err)
				}
				defer db.db.Exec("pragma query_only=off")
				loaded, _, _, err := db.LoadWithProjectBinding()
				if err != nil || loaded.LocalJob(id) != job {
					t.Fatalf("load: %v", err)
				}
				if err := db.SaveIfChanged(loaded); err != nil {
					t.Fatalf("unchanged pending jobs forced a save: %v", err)
				}
				return
			}
			if _, err := db.db.Exec("update records set record_json=json_set(cast(record_json as text),?,'changed') where object_name='AsyncApexJob'", field); err != nil {
				t.Fatal(err)
			}
			loaded, _, _, err := db.LoadWithProjectBinding()
			if err != nil || loaded.LocalJobCount() != 0 {
				t.Fatalf("mismatch left work: %v", err)
			}
			meta, err := db.Metadata()
			if err != nil || meta[localJobPrefix+string(id)] != "" {
				t.Fatal("payload still on disk")
			}
		})
	}
}

func TestLocalJobClaimReplacement(t *testing.T) {
	for _, mode := range []string{"fixture", "delta", "reset", "foreign", "unrelated"} {
		t.Run(mode, func(t *testing.T) {
			db, err := OpenSQLite(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			org := NewOrgState()
			EnsureStandardObject(&org, "AsyncApexJob")
			EnsureStandardObject(&org, "CronTrigger")
			id, trigger := ID("707000000000001"), ID("08e000000000001")
			now := time.Now().UTC()
			job := LocalJob{ID: id, Kind: "ScheduledApex", Trigger: trigger, Class: "Timer", Key: "submission", Due: now}
			org.SetLocalJob(id, job)
			row := Record{ID: id, Object: "AsyncApexJob", Fields: map[string]Value{
				"Status": StringValue("Queued"), "JobType": StringValue(job.Kind), "ApexClassName": StringValue(job.Class),
				"CronTriggerId": IDValue(trigger), "NotBefore": DateTimeValue(now.Format(time.RFC3339)),
			}}
			put := func(org *OrgState, r Record) {
				table := org.Objects[r.Object]
				table.PutRecord(r.ID, r)
				org.Objects[r.Object] = table
			}
			put(&org, row)
			put(&org, Record{ID: trigger, Object: "CronTrigger", Fields: map[string]Value{"State": StringValue("WAITING")}})
			if err := db.Save(org); err != nil {
				t.Fatal(err)
			}
			claimed := org.Clone()
			claimed.SetLocalJob(id, LocalJob{})
			row = row.Clone()
			row.Fields["Status"] = StringValue("Processing")
			put(&claimed, row)
			if err := db.ClaimLocalJob(org, claimed, id, nil); err != nil {
				t.Fatal(err)
			}
			before, err := db.Load()
			if err != nil {
				t.Fatal(err)
			}
			after := before.Clone()
			switch mode {
			case "foreign":
				_, err = db.db.Exec(`update records set record_json=json_set(cast(record_json as text),'$.localJobKey','different') where object_name='AsyncApexJob'`)
			case "reset":
				ResetData(&after)
				err = db.Save(after)
			default:
				target := id
				if mode == "unrelated" {
					target = "707000000000002"
				}
				if err := ApplyFixture(&after, Fixture{Objects: []FixtureObject{{Name: row.Object, Records: []FixtureRecord{{ID: target, Fields: row.Fields}}}}}); err != nil {
					t.Fatal(err)
				}
				if mode == "delta" {
					err = db.SaveDelta(before, after)
				} else {
					err = db.Save(after)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			lease, err := readJobLease(db.db)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "foreign" && mode != "unrelated" && lease.Owner != "" {
				t.Error("replacement left a claim")
			}
			if _, err := db.db.Exec(`update org_meta set value=json_set(value,'$.Expires',0) where key=?`, localJobLeaseKey); err != nil {
				t.Fatal(err)
			}
			if busy, err := db.CheckLocalJobLease(&after, now); err != nil || busy {
				t.Fatalf("recovery busy=%v err=%v", busy, err)
			}
			saved, err := db.Load()
			if err != nil {
				t.Fatal(err)
			}
			status := saved.Objects[row.Object].Records[id].Fields["Status"].String
			state := saved.Objects["CronTrigger"].Records[trigger].Fields["State"].String
			switch mode {
			case "reset":
				if status != "" || state != "" {
					t.Fatal("reset rows restored")
				}
			case "unrelated":
				if status != "Failed" || state != "ERROR" {
					t.Fatal("unrelated import lost the live claim")
				}
			default:
				if status != "Processing" || state != "WAITING" {
					t.Fatalf("changed replacement job or trigger: %s %s", status, state)
				}
			}
		})
	}
}

func TestPausedJobDoesNotBlockWorker(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "CronTrigger")
	now := time.Now().UTC()
	first, second := ID("first"), ID("second")
	job := LocalJob{ID: first, Kind: "ScheduledApex", Trigger: "hold", Due: now.Add(-time.Hour)}
	org.SetLocalJob(first, job)
	org.SetLocalJob(second, LocalJob{ID: second, Kind: "Queueable", Due: now})
	triggers := org.Objects["CronTrigger"]
	for _, tc := range []struct {
		state string
		want  ID
	}{{"PAUSED", second}, {"WAITING", first}} {
		triggers.PutRecord(job.Trigger, Record{ID: job.Trigger, Object: "CronTrigger", Fields: map[string]Value{"State": StringValue(tc.state)}})
		org.Objects["CronTrigger"] = triggers
		if got := org.DueLocalJob(now); got != tc.want {
			t.Errorf("%s chose %s, want %s", tc.state, got, tc.want)
		}
	}
}

func TestLocalJobBatchTriggerIdentity(t *testing.T) {
	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	org := NewOrgState()
	EnsureStandardObject(&org, "CronTrigger")
	EnsureStandardObject(&org, "AsyncApexJob")
	now := time.Now().UTC()
	job := LocalJob{ID: "707000000000001", Trigger: "08e000000000001", Key: "saved", Kind: "ScheduledBatch", Class: "Work", Creator: DefaultUserID, Due: now, TriggerOnly: true}
	org.SetLocalJob(job.ID, job)
	table := org.Objects["CronTrigger"]
	row := Record{ID: job.Trigger, Object: "CronTrigger", Fields: map[string]Value{
		"State": StringValue("PAUSED"), "OwnerId": IDValue(job.Creator),
		"CronExpression": StringValue("SimpleTrigger"), "NextFireTime": DateTimeValue(now.Format(time.RFC3339)),
	}}
	row.System.CreatedByID = job.Creator
	table.PutRecord(job.Trigger, row)
	org.Objects[row.Object] = table
	if err := db.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := db.Load()
	if err != nil || loaded.LocalJob(job.ID) != job || loaded.DueLocalJob(now) != "" {
		t.Fatalf("paused load: %v", err)
	}
	refreshed := loaded.Clone()
	refreshed.SetLocalJob(job.ID, LocalJob{})
	refreshed.RestoreLocalJobs(&loaded)
	if refreshed.LocalJob(job.ID) != job {
		t.Fatal("schema refresh discarded paused work")
	}
	if err := db.ClaimLocalJob(loaded, refreshed, job.ID, nil); err != ErrSQLiteSnapshotStale {
		t.Fatalf("paused claim: %v", err)
	}
	for _, field := range []string{"$.localJobKey", "$.system.createdById", "$.fields.OwnerId.id", "$.fields.NextFireTime.string", "$.fields.State.string"} {
		t.Run(field, func(t *testing.T) {
			if err := db.Save(org); err != nil {
				t.Fatal(err)
			}
			if _, err := db.db.Exec("update records set record_json=json_set(cast(record_json as text),?,'changed') where object_name='CronTrigger'", field); err != nil {
				t.Fatal(err)
			}
			loaded, err := db.Load()
			if err != nil || loaded.LocalJobCount() != 0 {
				t.Fatalf("replaced trigger retained work: %v", err)
			}
		})
	}
}
