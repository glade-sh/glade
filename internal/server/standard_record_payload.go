package server

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// These are the standard fields on the REST record resource for Task and
// Lead. Optional features and declared custom fields extend the baseline.
var standardRESTRecordFields = map[string][]string{
	"Lead": {
		"Address", "AnnualRevenue", "City", "CleanStatus", "Company",
		"CompanyDunsNumber", "ConvertedAccountId", "ConvertedContactId", "ConvertedDate", "ConvertedOpportunityId",
		"Country", "CreatedById", "CreatedDate", "DandbCompanyId", "Description",
		"Email", "EmailBouncedDate", "EmailBouncedReason", "Fax", "FirstName",
		"GeocodeAccuracy", "IndividualId", "Industry", "IsConverted", "IsDeleted",
		"IsUnreadByOwner", "Jigsaw", "JigsawContactId", "LastActivityDate", "LastModifiedById",
		"LastModifiedDate", "LastName", "LastReferencedDate", "LastViewedDate", "Latitude",
		"LeadSource", "Longitude", "MasterRecordId", "MobilePhone", "Name",
		"NumberOfEmployees", "OwnerId", "Phone", "PhotoUrl", "PostalCode",
		"Rating", "Salutation", "State", "Status", "Street",
		"SystemModstamp", "Title", "Website",
	},
	"Task": {
		"AccountId", "ActivityDate", "CallDisposition", "CallDurationInSeconds", "CallObject",
		"CallType", "CompletedDateTime", "CreatedById", "CreatedDate", "Description",
		"IsArchived", "IsClosed", "IsDeleted", "IsHighPriority", "IsRecurrence",
		"IsReminderSet", "LastModifiedById", "LastModifiedDate", "OwnerId", "Priority",
		"RecurrenceActivityId", "RecurrenceDayOfMonth", "RecurrenceDayOfWeekMask", "RecurrenceEndDateOnly", "RecurrenceInstance",
		"RecurrenceInterval", "RecurrenceMonthOfYear", "RecurrenceRegeneratedType", "RecurrenceStartDateOnly", "RecurrenceTimeZoneSidKey",
		"RecurrenceType", "ReminderDateTime", "Status", "Subject", "SystemModstamp",
		"TaskSubtype", "WhatId", "WhoId",
	},
}

func standardRESTRecordPayload(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, version string, id storage.ID, projection []string, projected bool) map[string]any {
	out := recordPayloadWithProjection(record, version, definition.APIName, id, nil, true)
	add := func(name string) {
		if strings.EqualFold(name, "CurrencyIsoCode") {
			name = "CurrencyIsoCode"
		}
		if name != "Id" && name != "attributes" {
			out[name] = standardRESTRecordField(record, definition.APIName, id, name)
		}
	}
	if projected {
		for _, name := range projection {
			add(name)
		}
		return out
	}
	// The baseline includes the fields exposed whether or not they have values.
	// Include other stored values while skipping defaults synthesized for fields
	// outside that baseline.
	for name, value := range record.Fields {
		if defaultValue, ok := record.InsertDefaults[name]; !ok || !storage.ValuesEqual(defaultValue, value) {
			add(name)
		}
	}
	for name, isNull := range record.ExplicitNulls {
		if isNull {
			add(name)
		}
	}
	for _, name := range standardRESTRecordFields[definition.APIName] {
		add(name)
	}
	for name, field := range definition.Fields {
		if field.DeprecatedAndHidden != nil && *field.DeprecatedAndHidden {
			continue
		}
		switch {
		case strings.EqualFold(name, "CurrencyIsoCode"):
			if slices.Contains(org.Features, "MultiCurrency") {
				add(name)
			}
		case name == "CountryCode" || name == "StateCode":
			if slices.Contains(org.Features, "StateAndCountryPicklist") {
				add(name)
			}
		default:
			if strings.HasSuffix(strings.ToLower(name), "__c") || storage.StandardFieldPolicyPreservesConfiguredField(definition, name) {
				add(name)
			}
		}
	}
	return out
}

func restSystemField(system storage.SystemFields, name string) string {
	switch name {
	case "CreatedById":
		return string(system.CreatedByID)
	case "CreatedDate":
		return system.CreatedDate
	case "LastModifiedById":
		return string(system.LastModifiedByID)
	case "LastModifiedDate":
		return system.LastModifiedDate
	case "OwnerId":
		return string(system.OwnerID)
	case "SystemModstamp":
		return system.SystemModstamp
	}
	return ""
}

func standardRESTRecordField(record storage.Record, objectName string, id storage.ID, name string) any {
	if name == "IsDeleted" {
		return record.System.IsDeleted
	}
	if value := restSystemField(record.System, name); value != "" {
		return restDateTime(value)
	}
	if value, ok := record.GetField(name); ok {
		return restRecordValueJSON(value)
	}
	if record.HasExplicitNull(name) {
		return nil
	}
	if objectName == "Lead" {
		switch name {
		case "CleanStatus":
			return "Pending"
		case "PhotoUrl":
			return "/services/images/photo/" + string(id)
		case "LastReferencedDate", "LastViewedDate":
			if record.System.CreatedDate != "" {
				return record.System.CreatedDate
			}
		}
	}
	if objectName == "Task" && name == "TaskSubtype" {
		return "Task"
	}
	return nil
}
