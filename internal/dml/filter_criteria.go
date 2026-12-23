package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// filterCriteriaUse names the filter criteria lookup of an object, the source
// objects whose criteria it accepts, and its name in the refusal.
type filterCriteriaUse struct {
	field, plural string
	sources       []string
}

var bundleFilterSources = []string{"ApptBundleAggrPolicy", "ApptBundleConfig", "ApptBundlePolicy"}

// NATIVE internal/apextest/testdata/conformance/recordset_filter_criteria/org.tsv
var filterCriteriaUses = map[materializedDMLObject]filterCriteriaUse{
	"ApptBundleAggrPolicy": {"FilterCriteriaId", "Appointment Bundle Aggregation Policies", bundleFilterSources},
	bundleConfigObject:     {"CriteriaForAutoUnbundlingId", "Appointment Bundle Configs", bundleFilterSources},
	bundlePolicyObject:     {"FilterCriteriaId", "Appointment Bundle Policies", bundleFilterSources},
	"Shift":                {"RecordsetFilterCriteriaId", "Shifts", []string{"Shift"}},
}

// validateFilterCriteriaUse refuses a filter criteria made for another object.
// Below API 52 criteria have no SourceObject; such criteria serve shifts only.
func (e *Engine) validateFilterCriteriaUse(record storage.Record) error {
	use, ok := filterCriteriaUses[materializedDMLObject(record.Object)]
	if !ok {
		return nil
	}
	id := fieldServiceReference(record, use.field)
	if id == "" {
		return nil
	}
	_, criteria, found := storage.LookupRecordByID(e.Org.Objects["RecordsetFilterCriteria"].Records, id)
	if !found {
		return nil
	}
	source := "Shift"
	if value, _ := criteria.GetField("SourceObject"); value.String != "" {
		source = value.String
	}
	if slices.ContainsFunc(use.sources, func(accepted string) bool { return strings.EqualFold(accepted, source) }) {
		return nil
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{use.field}, "The filter criteria isn't available for %s. Enter a different filter criteria, or remove it.", use.plural)
}

// filterCriteriaSources maps each object filter criteria can be made for to
// the first API that lists it.
var filterCriteriaSources = map[string]int{
	"ApptBundleAggrPolicy": 52, "ApptBundleConfig": 52, "ApptBundlePolicy": 52, "MaintenanceWorkRule": 52, "Shift": 52,
	"RecordsetFltrCritMonitor": 56, "TimeSlot": 57, "ContractLineOutcome": 58,
}

// validateFilterCriteriaSource checks the source object of new filter criteria
// before any other required field.
func (e *Engine) validateFilterCriteriaSource(record storage.Record) error {
	const field = "SourceObject"
	major, known := apexversion.Major(e.Options.ApexSourceAPIVersion)
	if materializedDMLObject(record.Object) != "RecordsetFilterCriteria" || !known || major < 52 {
		return nil
	}
	value, _ := record.GetField(field)
	if value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{field}, "Something's not right with your filter criteria. The source object isn't valid, or you don't have access.")
	}
	for source, introduced := range filterCriteriaSources {
		if strings.EqualFold(source, value.String) && major >= introduced {
			return nil
		}
	}
	return labeledRestrictedPicklistValueError(field, storage.Field{Label: "Source Object"}, value.String)
}
