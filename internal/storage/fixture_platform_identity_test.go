package storage

import "testing"

func TestPlatformSeedFollowsFixtureIdentity(t *testing.T) {
	for _, edited := range []bool{false, true} {
		org := NewOrgState()
		EnsureDeterministicPlatformData(&org)
		const id = defaultAutomatedProcessUserID
		user := org.Objects["User"].Records[id]
		if edited {
			user.Fields["Username"] = StringValue("saved")
		}
		before := user.Fields["Username"]
		snapshot := SnapshotRuntimeOrg(&org)
		for _, suffix := range []string{"7", "8"} {
			f := NewFixture()
			f.Org.OrgID = DefaultOrgID[:14] + suffix
			if err := f.ApplyAndDiscard(&snapshot); err != nil {
				t.Fatal(err)
			}
			EnsureDeterministicPlatformData(&snapshot)
			want := automatedProcessSeed(id, ID(snapshot.OrgID)).Fields["Username"]
			if edited {
				want = before
			}
			if !ValuesEqual(snapshot.Objects["User"].Records[id].Fields["Username"], want) {
				t.Errorf("wrong platform identity after fixture, edited=%t", edited)
			}
		}
		RemoveSeededAutomatedProcessUser(&snapshot)
		if _, present := snapshot.Objects["User"].Records[id]; present != edited {
			t.Errorf("saved platform user present=%t, edited=%t", present, edited)
		}
		if !ValuesEqual(org.Objects["User"].Records[id].Fields["Username"], before) {
			t.Error("fixture changed the original snapshot")
		}
	}
}

func TestSeedSeparatesAutomatedUsers(t *testing.T) {
	const clean = ID("005000000000031")
	const process = ID("005000000000032")
	for _, both := range []bool{false, true} {
		org := NewOrgState()
		EnsureDeterministicPlatformData(&org)
		users := org.Objects["User"]
		users.PutRecord(clean, Record{ID: clean, Object: "User", Fields: map[string]Value{
			"UserType": StringValue("AutomatedProcess"), "Name": StringValue("Data.com Clean"),
		}})
		if both {
			users.PutRecord(process, Record{ID: process, Object: "User", Fields: map[string]Value{
				"UserType": StringValue("AutomatedProcess"), "Name": StringValue("Automated Process"),
			}})
		}
		org.Objects["User"] = users
		EnsureDeterministicPlatformData(&org)
		EnsureDeterministicPlatformData(&org)
		got := org.Objects["User"].Records
		if got[clean].Fields["FirstName"].String == "Automated" {
			t.Error("assigned event principal fields to a different user")
		}
		want := defaultAutomatedProcessUserID
		if both {
			want = process
		}
		if got[want].Fields["Name"].String != "Automated Process" || got[want].Fields["ProfileId"].ID == "" {
			t.Error("missing process principal")
		}
		if both && got[defaultAutomatedProcessUserID].ID != "" {
			t.Error("duplicate generated process principal")
		}
		if org.Objects["UserLogin"].Records["0Yw000000000002"].Fields["UserId"].ID != want {
			t.Error("stale generated login")
		}
	}
}

func TestPreviousPlatformSeedKeepsEdits(t *testing.T) {
	for _, change := range []string{"unchanged", "alias", "username", "timestamp", "extra"} {
		t.Run(change, func(t *testing.T) {
			org := NewOrgState()
			org.OrgID = DefaultOrgID[:14] + "3"
			EnsureDeterministicPlatformData(&org)
			org.OrgID = DefaultOrgID[:14] + "4"
			users := org.Objects["User"]
			row := users.Records[defaultAutomatedProcessUserID]
			switch change {
			case "alias":
				row.Fields["Alias"] = StringValue("edited")
			case "username":
				row.Fields["Username"] = StringValue("edited")
			case "timestamp":
				row.System.LastModifiedDate = "2025-01-01T00:00:00Z"
			case "extra":
				row.Fields["Title"] = StringValue("Local")
			}
			users.PutRecord(row.ID, row)
			org.Objects["User"] = users
			if RemoveSeededAutomatedProcessUser(&org) != (change == "unchanged") {
				t.Error("incorrect previous-seed detection")
			}
		})
	}
}

func TestProcessLoginKeepsSavedSettings(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	const login = "0Yw000000000002"
	org.Objects["UserLogin"].Records[login].Fields["IsFrozen"] = BooleanValue(true)
	const id = "005000000000032"
	users := org.Objects["User"]
	users.PutRecord(id, Record{ID: id, Object: "User", Fields: map[string]Value{
		"UserType": StringValue("AutomatedProcess"), "Name": StringValue("Automated Process"),
	}})
	org.Objects["User"] = users
	EnsureDeterministicPlatformData(&org)
	saved := org.Objects["UserLogin"].Records[login]
	if saved.Fields["UserId"].ID != defaultAutomatedProcessUserID || !saved.Fields["IsFrozen"].Boolean {
		t.Error("changed the saved login")
	}
}
