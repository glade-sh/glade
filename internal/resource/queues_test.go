package resource

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func queueProject(t *testing.T, files map[string]string) project.Project {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for name, body := range files {
		writeFile(t, filepath.Join(root, "force-app/main/default/queues", name), body)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestApplyProjectQueuesNilAndEmpty(t *testing.T) {
	p := queueProject(t, nil)
	if err := ApplyProjectQueues(nil, p); err != nil {
		t.Fatalf("nil org: %v", err)
	}
	org := &storage.OrgState{}
	if err := ApplyProjectQueues(org, p); err != nil {
		t.Fatalf("no queues: %v", err)
	}
	if _, ok := org.Objects["Group"]; ok {
		t.Fatal("no queue files must leave the org untouched")
	}
}

func TestApplyProjectQueuesProjectsGroupsAndSobjects(t *testing.T) {
	p := queueProject(t, map[string]string{
		"Support.queue-meta.xml": `<Queue xmlns="http://soap.sforce.com/2006/04/metadata">
  <name>Support Queue</name>
  <email> support@example.com </email>
  <doesSendEmailToMembers>true</doesSendEmailToMembers>
  <queueSobject><sobjectType>Case</sobjectType></queueSobject>
  <queueSobject><sobjectType>case</sobjectType></queueSobject>
  <queueSobject><sobjectType> </sobjectType></queueSobject>
  <queueSobject><sobjectType>Lead</sobjectType></queueSobject>
</Queue>`,
		"Triage.queue-meta.xml": `<Queue xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Triage_Q</fullName><name>Triage</name></Queue>`,
	})
	org := &storage.OrgState{}
	if err := ApplyProjectQueues(org, p); err != nil {
		t.Fatal(err)
	}
	groups := org.Objects["Group"].Records
	if len(groups) != 2 {
		t.Fatalf("groups = %d", len(groups))
	}
	byDev := map[string]storage.Record{}
	for _, r := range groups {
		if r.Fields["Type"].String != "Queue" || !r.Fields["DoesIncludeBosses"].Boolean || r.Fields["RelatedId"].Kind != storage.ValueNull {
			t.Fatalf("bad queue shape: %+v", r.Fields)
		}
		byDev[r.Fields["DeveloperName"].String] = r
	}
	support, ok := byDev["Support"]
	if !ok {
		t.Fatalf("file-name developer name missing: %v", byDev)
	}
	if support.Fields["Name"].String != "Support Queue" || support.Fields["Email"].String != "support@example.com" || !support.Fields["DoesSendEmailToMembers"].Boolean {
		t.Fatalf("support = %+v", support.Fields)
	}
	triage, ok := byDev["Triage_Q"]
	if !ok || triage.Fields["Email"].Kind != storage.ValueNull || triage.Fields["DoesSendEmailToMembers"].Boolean {
		t.Fatalf("triage = %+v ok=%v", triage.Fields, ok)
	}
	var linked []string
	for _, l := range org.Objects["QueueSobject"].Records {
		if l.Fields["QueueId"].ID != support.ID {
			t.Fatalf("link on wrong queue: %+v", l.Fields)
		}
		linked = append(linked, l.Fields["SobjectType"].String)
	}
	if len(linked) != 2 {
		t.Fatalf("linked = %v, want Case and Lead once each", linked)
	}
	if org.IDSequences["Group"] != 2 || org.IDSequences["QueueSobject"] != 2 {
		t.Fatalf("sequences = %v", org.IDSequences)
	}

	// Re-applying updates in place: no new groups or links.
	if err := ApplyProjectQueues(org, p); err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Group"].Records) != 2 || len(org.Objects["QueueSobject"].Records) != 2 {
		t.Fatalf("reapply duplicated rows: %d groups, %d links", len(org.Objects["Group"].Records), len(org.Objects["QueueSobject"].Records))
	}
}

func TestApplyProjectQueuesRejectsMalformedXML(t *testing.T) {
	p := queueProject(t, map[string]string{"Bad.queue-meta.xml": "<Queue><name>"})
	err := ApplyProjectQueues(&storage.OrgState{}, p)
	if err == nil || !strings.Contains(err.Error(), "load Queue metadata") {
		t.Fatalf("err = %v", err)
	}
}
