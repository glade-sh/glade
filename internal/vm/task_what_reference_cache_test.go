package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestTaskWhatReferenceCacheSeparatesSourceAPIBands(t *testing.T) {
	machine := describeKeyMachine()
	machine.Org.Features = append(machine.Org.Features, project.PlainDeveloperObjectShape)
	machine.EnableTestContext()
	machine.currentMethod = Method{ClassName: "DescribeTest", APIVersion: "50.0", SourceContextBound: true}
	machine.storeFieldDescribeCacheAliases("Task", "Task.WhatId", "WhatId", Int(50))

	for _, version := range []string{"51.0", "62.0"} {
		machine.currentMethod.APIVersion = version
		for _, field := range []string{"WhatId", "Task.WhatId"} {
			if _, found := machine.lookupFieldDescribeCache("Task", field); found {
				t.Fatalf("API %s reused a cached describe for %s", version, field)
			}
		}
		machine.storeFieldDescribeCacheAliases("Task", "Task.WhatId", "WhatId", String(version))
	}

	for _, field := range []string{"WhatId", "Task.WhatId"} {
		machine.currentMethod.APIVersion = "54.0"
		if value, found := machine.lookupFieldDescribeCache("Task", field); !found || value.Text != "51.0" {
			t.Fatalf("API 54 missed the API 51 cache entry for %s", field)
		}
		machine.currentMethod.APIVersion = "50.0"
		if value, found := machine.lookupFieldDescribeCache("Task", field); !found || value.Int != 50 {
			t.Fatalf("later callers replaced the API 50 cache entry for %s", field)
		}
	}
}

func TestTaskWhatReferenceCacheKeepsUncapturedContextsSeparate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		object string
		field  string
		change func(*VM)
	}{
		{name: "trigger", change: func(vm *VM) { vm.currentTrigger = true }},
		{name: "no saved caller", change: func(vm *VM) { vm.currentMethod.ClassName = "" }},
		{name: "outside test", change: func(vm *VM) { vm.testContext = nil }},
		{name: "other org shape", change: func(vm *VM) { vm.Org.Features = nil }},
		{name: "other object", object: "Event", field: "WhatId"},
		{name: "other field", object: "Task", field: "WhoId"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := describeKeyMachine()
			machine.Org.Features = append(machine.Org.Features, project.PlainDeveloperObjectShape)
			machine.EnableTestContext()
			machine.currentMethod = Method{ClassName: "DescribeTest", APIVersion: "50.0", SourceContextBound: true}
			machine.storeFieldDescribeCacheAliases("Task", "Task.WhatId", "WhatId", Int(50))

			if tc.change != nil {
				tc.change(machine)
			}
			object, field := tc.object, tc.field
			if object == "" {
				object, field = "Task", "WhatId"
			}
			if got := machine.fieldDescribeCacheKey(object, field).TaskWhatReferences; got != taskWhatReferencesCurrent {
				t.Fatalf("uncaptured context used the legacy reference band %d", got)
			}
			if _, found := machine.lookupFieldDescribeCache(object, field); found {
				t.Fatalf("uncaptured context reused the saved-test describe")
			}
		})
	}
}
