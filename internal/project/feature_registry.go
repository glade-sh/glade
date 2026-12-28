package project

import (
	"strings"
)

// FeatureConsumer names a source file that reads a feature. The drift test
// opens File and requires the feature name in it, so a stale entry fails.
// Features read only through the embedded standard-field policy data cite that
// data file and are checked against storage.PolicyFeatureNames.
type FeatureConsumer struct {
	Component string // "storage", "vm", "resource", "project", "sema", "dml" or "storage-policy-data"
	File      string // path relative to the repository root
}

// ScratchFeatureDescriptor describes a scratch definition feature recognized by Glade.
type ScratchFeatureDescriptor struct {
	Name      string            // Canonical feature name (case-preserving)
	Aliases   []string          // Alternative spellings/aliases recognized by Glade
	HasArg    bool              // Whether feature accepts an argument suffix like :N
	Prefix    bool              // Whether feature matches as a prefix (e.g. HealthCloud)
	Consumers []FeatureConsumer // Real consumers in Glade codebase
}

var scratchFeatureRegistry = []ScratchFeatureDescriptor{
	{
		Name: "ApexApprovalLockUnlock",
		Consumers: []FeatureConsumer{
			{"vm", "internal/vm/automation_runtime.go"},
		},
	},
	{
		Name: "Knowledge",
		Consumers: []FeatureConsumer{
			{"sema", "internal/sema/type_members.go"},
		},
	},
	{
		Name: "PersonAccounts",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
			{"storage", "internal/storage/standard_fields.go"},
		},
	},
	{
		Name: "MultiCurrency",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
			{"storage", "internal/storage/currency_default.go"},
			{"vm", "internal/vm/dispatch.go"},
			{"vm", "internal/vm/json_query_functions.go"},
			{"vm", "internal/vm/soql_runtime.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "Sites",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name:    "Communities",
		Aliases: []string{"FlowSites"},
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
			{"storage", "internal/storage/fixture_organization_groups.go"},
			{"vm", "internal/vm/dispatch.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "StateAndCountryPicklist",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name: "ContactsToMultipleAccounts",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name:    "PlatformCache",
		Aliases: []string{"ProviderFreePlatformCache"},
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name: "EnableSetPasswordInApi",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_features.go"},
		},
	},
	{
		Name:   "AddCustomApps",
		HasArg: true,
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name: "AnalyticsAdminPerms",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_features.go"},
		},
	},
	{
		Name:   "HealthCloud",
		Prefix: true,
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_features.go"},
		},
	},
	{
		Name: "LightningExperience",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_features.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "Chatter",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_features.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "EinsteinVisits",
		Consumers: []FeatureConsumer{
			{"dml", "internal/dml/assessment_task.go"},
		},
	},
	{
		Name: "PublicSectorAccess",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/platform_child_relationships_industries.go"},
			{"storage", "internal/storage/org_object_availability.go"},
		},
	},
	{
		Name: "Quotes",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_object_availability.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "B2CLoyaltyManagement",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_object_availability.go"},
			{"vm", "internal/vm/permissions_runtime.go"},
		},
	},
	{
		Name: "OrderManagement",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/org_object_availability.go"},
		},
	},
	{
		// api68_native integration: without this feature each @IntegrationTest
		// reports the native deploy problem.
		Name: "ApexIntegrationTests",
		Consumers: []FeatureConsumer{
			{"sema", "internal/sema/annotation_contracts.go"},
			{"apextest", "internal/apextest/runner.go"},
		},
	},
	{
		// api68_native crypto-ec/crypto-jwe: without this feature the EC key
		// and JWE Crypto methods raise SecurityException.
		Name:      "PlatformEncryption",
		Consumers: []FeatureConsumer{{"vm", "internal/vm/crypto_key_service.go"}},
	},
	{
		Name:      "Territory2",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "AccountTeams",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "Forecasts",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "OpportunityTeam",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "OpportunitySplits",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}},
	},
	{
		Name:      "EnhancedNotes",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/fixture.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "OmniChannel",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "Surveys",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "CampaignInfluence2Enabled",
		Consumers: []FeatureConsumer{{"vm", "internal/vm/class_lookup.go"}, {"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "KnowledgeEnabled",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "NetworksEnabled",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"resource", "internal/resource/networks.go"}, {"sema", "internal/sema/automation_contracts.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "OrderManagementEnabled",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name: "B2BCommerce",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
		},
	},
	{
		Name: "CommerceEnabled",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "MiddleNameEnabled",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "NameSuffixEnabled",
		Consumers: []FeatureConsumer{
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "OrdersEnabled",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
			{"vm", "internal/vm/describe_runtime.go"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "EnhancedCommerceOrders",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
			{"project", "internal/project/project.go"},
		},
	},
	{
		Name: "ReductionOrders",
		Consumers: []FeatureConsumer{
			{"project", "internal/project/project.go"},
			{"dml", "internal/dml/commerce_validation.go"},
			{"dml", "internal/dml/order_status.go"},
		},
	},
	{
		Name: "CommerceContractPricing",
		Consumers: []FeatureConsumer{
			{"project", "internal/project/project.go"},
			{"sema", "internal/sema/platform_availability.go"},
		},
	},
	{
		Name:      "Fundraising",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}},
	},
	{
		Name:      "FundraisingEnabled",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}, {"project", "internal/project/project.go"}},
	},
	{
		Name:      "DocGen",
		Consumers: []FeatureConsumer{{"storage", "internal/storage/org_object_availability.go"}},
	},
	{
		Name: "LiveMessage",
		Consumers: []FeatureConsumer{
			{"storage", "internal/storage/standard_fields.go"},
			{"vm", "internal/vm/child_relationship_filter.go"},
		},
	},
	{
		Name: "LiveAgent",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
		},
	},
	{
		Name: "WorkCapacity",
		Consumers: []FeatureConsumer{
			{"vm", "internal/vm/saved_work_capacity_fault.go"},
			{"dml", "internal/dml/saved_capacity_insert.go"},
		},
	},
	{
		Name: "SocialCustomerService",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
		},
	},
	{
		Name: "EnhancedNotes",
		Consumers: []FeatureConsumer{
			{"project", "internal/project/project.go"},
			{"storage", "internal/storage/fixture.go"},
		},
	},
	{
		Name: "LiveAgentEnabled",
		Consumers: []FeatureConsumer{
			{"storage-policy-data", "internal/storage/standard_field_policy.json"},
			{"project", "internal/project/project.go"},
			{"dml", "internal/dml/related_record_validation.go"},
		},
	},
	{
		Name: "LiveMessageEnabled",
		Consumers: []FeatureConsumer{
			{"project", "internal/project/project.go"},
			{"dml", "internal/dml/validation.go"},
		},
	},
	{
		// Synthesized from objectSettings.<object>.defaultRecordType, one
		// token per object (ObjectDefaultRecordType<object>).
		Name:      ObjectDefaultRecordTypeFeature,
		Prefix:    true,
		Consumers: []FeatureConsumer{{"project", "internal/project/project.go"}},
	},
	{
		Name: "ApexUserModeWithPermset",
		Consumers: []FeatureConsumer{
			{"vm", "internal/vm/execution_policy.go"},
		},
	},
}

// ReadScratchFeatures returns the list of all scratch definition feature names and aliases
// recognized and read by Glade.
func ReadScratchFeatures() []string {
	var out []string
	for _, desc := range scratchFeatureRegistry {
		out = append(out, desc.Name)
		out = append(out, desc.Aliases...)
	}
	return out
}

// ScratchFeatureDescriptors returns descriptors for all registered scratch features.
func ScratchFeatureDescriptors() []ScratchFeatureDescriptor {
	return append([]ScratchFeatureDescriptor(nil), scratchFeatureRegistry...)
}

// IsMappedScratchFeature reports whether Glade reads the given scratch
// definition feature. Matching is case-insensitive. AddCustomApps is read only
// as AddCustomApps:N with a numeric N. HealthCloud matches any suffix. Every
// other name must match exactly, so a suffixed name is unread.
func IsMappedScratchFeature(feature string) bool {
	lower := strings.ToLower(strings.TrimSpace(feature))
	if lower == "" {
		return false
	}
	for _, desc := range scratchFeatureRegistry {
		names := append([]string{desc.Name}, desc.Aliases...)
		for _, name := range names {
			name = strings.ToLower(name)
			switch {
			case desc.HasArg:
				arg, ok := strings.CutPrefix(lower, name+":")
				if ok && arg != "" && strings.Trim(arg, "0123456789") == "" {
					return true
				}
			case desc.Prefix:
				if strings.HasPrefix(lower, name) {
					return true
				}
			case lower == name:
				return true
			}
		}
	}
	return false
}
