package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestB2BApprovalSubmissionWhatIDWarmSourceVersion(t *testing.T) {
	for _, object := range []string{"Task", "Event"} {
		for _, order := range [][2]string{{"61.0", "62.0"}, {"62.0", "61.0"}} {
			t.Run(object+"/"+order[0]+"-then-"+order[1], func(t *testing.T) {
				org := storage.NewOrgState()
				storage.ApplyProjectOrgShape(&org, []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
				storage.EnsureStandardObject(&org, object)
				machine := New(nil)
				machine.SetOrg(&org)
				for _, api := range order {
					machine.currentMethod = Method{APIVersion: api, SourceContextBound: true}
					desc, err := machine.describeFieldValue(object, "WhatId")
					if err != nil {
						t.Fatal(err)
					}
					got := slices.ContainsFunc(desc.Fields["referenceTo"].Coll.GetList(), func(target Value) bool {
						name, _ := sObjectTypeTokenObjectName(target)
						return name == "ApprovalSubmission"
					})
					if want := api == "62.0"; got != want {
						t.Errorf("API %s: ApprovalSubmission target present = %t, want %t", api, got, want)
					}
				}
			})
		}
	}
}
