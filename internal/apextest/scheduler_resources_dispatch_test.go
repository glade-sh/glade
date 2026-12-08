package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSchedulerResourcesSourceOwnedDispatch(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{
		"sourceApiVersion": "67.0",
		"packageDirectories": [{"path": "force-app", "default": true}]
	}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "lxscheduler.cls"), `public class lxscheduler {
		public class SchedulerResources {
			public String getAppointmentCandidates(String request) { return request; }
			public String getAppointmentSlots(String request) { return request; }
		}
	}`)
	writeFile(t, filepath.Join(classes, "SchedulerResourceProbe.cls"), `@IsTest private class SchedulerResourceProbe {
		@IsTest static void candidates() {
			lxscheduler.SchedulerResources resources = new lxscheduler.SchedulerResources();
			System.assertEquals('candidates', resources.getAppointmentCandidates('candidates'));
		}
		@IsTest static void slots() {
			lxscheduler.SchedulerResources resources = new lxscheduler.SchedulerResources();
			System.assertEquals('slots', resources.getAppointmentSlots('slots'));
		}
	}`)
	index := loadTestIndex(t, root)
	result := Run(index, Options{SelectedClasses: []string{"SchedulerResourceProbe"}, NoDiskCache: true, Parallelism: 1})
	if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 2 {
		t.Fatalf("expected two source-owned SchedulerResources cases, got %+v", result)
	}
	for _, c := range result.Suites[0].Cases {
		if c.Status != testreport.StatusPass {
			t.Errorf("%s: status=%s, problem=%+v", c.MethodName, c.Status, c.Problem)
		}
	}
}
