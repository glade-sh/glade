package storage

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// ActivityTargetBeforeAPI62 reproduces the early source-version boundaries
// shared by saved Task/Event WhatId tests and plain anonymous and REST describes.
func ActivityTargetBeforeAPI62(target string, api int) bool {
	switch strings.ToLower(target) {
	case "apptbundleaggrdurdnscale", "apptbundleaggrpolicy", "apptbundleconfig", "apptbundlepolicy",
		"apptbundlepolicysvcterr", "apptbundlepropagatepolicy", "apptbundlerestrictpolicy",
		"apptbundlesortpolicy", "productservicecampaignitem", "shiftpatternentry", "shipmentitem",
		"travelmode":
		return api < 51
	case "assetaccountparticipant", "assetcontactparticipant", "attributedefinition":
		return api < 55
	case "attributepicklist", "attributepicklistvalue":
		return api < 57
	case "privacyrtbfrequest":
		return api < 59
	case "schedulingworkspace", "schedulingworkspaceterritory":
		return api < 60
	case "geolocationbasedaction":
		return api < 61
	case "approvalsubmission", "approvalsubmissiondetail", "approvalworkitem":
		return api < 62
	}
	return false
}

// Enterprise is a strict subset of the plain Developer activity targets.
// NATIVE apextest/testdata/native-capture/whatid_targets_fresh/org.tsv, shape E.
func enterpriseActivityTarget(target string) bool {
	switch strings.ToLower(target) {
	case "account", "approvalsubmission", "approvalsubmissiondetail", "approvalworkitem", "asset",
		"assetrelationship", "campaign", "case", "commsubscriptionconsent", "contactrequest", "contract",
		"contractlineitem", "devopsactivitylog", "devopsenvdeployment", "devopsenvdeploymentmbr",
		"devopsenvironment", "devopsrequestinfo", "entitlement", "image", "listemail", "liveagentsession",
		"livechattranscript", "location", "opportunity", "order", "partyconsent", "processexception",
		"product2", "servicecontract", "sfdcpartnersbscroffer", "solution", "workorder",
		"workorderlineitem":
		return true
	}
	return false
}

// PlainDescribeProfile selects the measured anonymous inventory and activity
// target profile. The Developer scratch definition with password API access
// and Lightning desktop had the same standard keys and targets as plain P0.
func (org *OrgState) PlainDescribeProfile(api68Profile string) string {
	if api68Profile == "P0" || api68Profile == "P11" {
		return api68Profile
	}
	features := org.ResolvedFeaturesReadOnly()
	if !hasCanonicalFeature(features, project.StandardFieldEditionDeveloper) || !hasCanonicalFeature(features, "EnableSetPasswordInApi") || !hasCanonicalFeature(features, "LightningExperience") {
		return ""
	}
	for _, feature := range features {
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape, "EnableSetPasswordInApi", "LightningExperience":
		default:
			return ""
		}
	}
	return "P0"
}

// PlainActivityReferenceTargets filters the field's target list for the two
// captured plain org shapes. Other profiles and APIs retain their catalog.
// Non-standard relationship targets belong to the supplied org definition.
func PlainActivityReferenceTargets(profile string, api int, existing []string) []string {
	if (profile != "P0" && profile != "P11") || api < 50 || api > 68 {
		return nil
	}
	targets := make([]string, 0, len(existing))
	for _, target := range existing {
		if strings.Contains(target, "__") {
			targets = append(targets, target)
			continue
		}
		if ActivityTargetBeforeAPI62(target, api) || plainActivityTargetBeforeAPI(target, api) {
			continue
		}
		if profile == "P11" && !enterpriseActivityTarget(target) {
			continue
		}
		if profile == "P0" && target != "ShiftAllocationRequest" && !PlainDeveloperObjectPresent(target, PlainDeveloperAnonymous62|PlainDeveloperAnonymous67) {
			continue
		}
		targets = append(targets, target)
	}
	if profile == "P0" && api == 68 && slices.Contains(targets, "Shift") && !slices.Contains(targets, "ShiftAllocationRequest") {
		targets = append(targets, "ShiftAllocationRequest")
	}
	slices.Sort(targets)
	return targets
}

func plainActivityTargetBeforeAPI(target string, api int) bool {
	switch strings.ToLower(target) {
	case "devopsenvironment":
		return api < 64
	case "devopsactivitylog", "devopsenvdeployment", "devopsenvdeploymentmbr", "devopsrequestinfo",
		"sfdcpartnersbscroffer":
		return api < 65
	case "paygroup", "payperiod":
		return api < 66
	case "shiftallocationrequest":
		return api < 68
	}
	return false
}
