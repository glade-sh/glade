package server

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// internal/storage/testdata/whole_org_digest_facets/org.tsv records REST and
// Tooling inventories on these three Developer scratch definitions.
func (s *Server) hasFinanceInventory(version string) bool {
	if capturedRESTMajor(version) == 0 {
		return false
	}
	profile, _ := storage.StandardDescribeCaptureProfile(s.Org.ResolvedFeaturesReadOnly())
	return profile == "P0" || profile == "P1" || (profile == "P8" && s.Org.HasFeatureReadOnly("OrderManagementEnabled"))
}

// The inventory probes describe the three standard objects and a local
// currency-bearing custom object. Other object describes use normal routing.
func (s *Server) financeInventoryObject(name string) bool {
	switch name {
	case "Account", "Opportunity", "FinanceTransaction":
		return true
	}
	if !strings.HasSuffix(name, "__c") || storage.IsKnownStandardObject(name) || storage.IsNamespacedCustomFieldName(name) {
		return false
	}
	object, ok := s.Org.Objects[name]
	if !ok || storage.IsCustomSettingDefinition(object.Definition) {
		return false
	}
	for _, field := range object.Definition.Fields {
		if field.DisplayType == "CURRENCY" {
			return true
		}
	}
	return false
}

// A metadata read can describe a catalog object before the first stored row.
// Materialize it on a request-local view so other routes retain their inventory.
func (s *Server) financeInventoryOrg() storage.OrgState {
	view := s.Org.CloneObjectsShallow(1)
	if _, present := view.Objects["FinanceTransaction"]; !present {
		storage.EnsureStandardObject(&view, "FinanceTransaction")
	}
	return view
}

func financeInventoryField(def storage.ObjectDefinition, field storage.Field) bool {
	if field.APIName == "CurrencyIsoCode" && field.Type == storage.FieldPicklist {
		switch def.APIName {
		case "FinanceTransaction", "Account", "Opportunity":
			return true
		}
		return strings.HasSuffix(def.APIName, "__c") && !storage.IsKnownStandardObject(def.APIName) &&
			!storage.IsNamespacedCustomFieldName(def.APIName) && !storage.IsCustomSettingDefinition(def)
	}
	return storage.IsFinanceTransactionDescribeField(def.APIName, field.APIName)
}

// Seed the Tooling view before query execution. Predicates, projections and
// pagination then use the same values, including fields absent from SELECT.
func (s *Server) financeToolingInventoryOrg() storage.OrgState {
	view := s.financeInventoryOrg()
	storage.EnsureStandardObject(&view, "FieldDefinition")
	table, _ := storage.EnsureMutableObjectRecords(&view, "FieldDefinition")
	for _, object := range view.Objects {
		def := object.Definition
		for _, field := range def.Fields {
			if !financeInventoryField(def, field) {
				continue
			}
			id := storage.ID(def.APIName + "." + field.APIName)
			if _, saved := table.Records[id]; saved {
				continue
			}
			row := soql.VirtualFieldDefinitionRecord(def, field)
			nillable := storage.FieldFlagValue(field.Nillable, !field.Required)
			var dataType string
			switch field.DisplayType {
			case "PICKLIST":
				dataType = "Picklist"
				if field.APIName == "CurrencyIsoCode" {
					// Tooling describes the stored currency. REST also allows
					// omission when a write can supply the row's default.
					nillable = false
				}
			case "CURRENCY":
				dataType = fmt.Sprintf("Currency(%d, %d)", field.Precision-field.Scale, field.Scale)
			case "DATETIME":
				dataType = "Date/Time"
			default:
				continue
			}
			row.Fields["DataType"] = storage.StringValue(dataType)
			row.Fields["IsNillable"] = storage.BooleanValue(nillable)
			table.PutRecord(id, row)
		}
	}
	view.Objects["FieldDefinition"] = *table
	return view
}
