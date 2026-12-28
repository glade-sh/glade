package storage

// ensureDefaultUserRoles materializes the fresh Developer hierarchy observed in
// no_row_seed_inventory at APIs 62 and 67. Existing identities and fields win.
func ensureDefaultUserRoles(org *OrgState) {
	roles := []struct{ developerName, name, parent string }{
		{"CEO", "CEO", ""},
		{"CFO", "CFO", "CEO"},
		{"COO", "COO", "CEO"},
		{"SVPCustomerServiceSupport", "SVP, Customer Service & Support", "CEO"},
		{"SVPHumanResources", "SVP, Human Resources", "CEO"},
		{"SVPSalesMarketing", "SVP, Sales & Marketing", "CEO"},
		{"CustomerSupportInternational", "Customer Support, International", "SVPCustomerServiceSupport"},
		{"CustomerSupportNorthAmerica", "Customer Support, North America", "SVPCustomerServiceSupport"},
		{"InstallationRepairServices", "Installation & Repair Services", "SVPCustomerServiceSupport"},
		{"VPInternationalSales", "VP, International Sales", "SVPSalesMarketing"},
		{"VPMarketing", "VP, Marketing", "SVPSalesMarketing"},
		{"VPNorthAmericanSales", "VP, North American Sales", "SVPSalesMarketing"},
		{"MarketingTeam", "Marketing Team", "VPMarketing"},
		{"DirectorChannelSales", "Director, Channel Sales", "VPNorthAmericanSales"},
		{"DirectorDirectSales", "Director, Direct Sales", "VPNorthAmericanSales"},
		{"ChannelSalesTeam", "Channel Sales Team", "DirectorChannelSales"},
		{"EasternSalesTeam", "Eastern Sales Team", "DirectorDirectSales"},
		{"WesternSalesTeam", "Western Sales Team", "DirectorDirectSales"},
	}
	ids := make(map[string]ID, len(roles))
	for _, role := range roles {
		parent := NullValue()
		if role.parent != "" {
			parent = IDValue(ids[role.parent])
		}
		ids[role.developerName] = putDefaultSetupRecord(org, "UserRole", "DeveloperName", 1, map[string]Value{
			"DeveloperName": StringValue(role.developerName), "Name": StringValue(role.name), "ParentRoleId": parent,
		})
	}
}

// RoleGroups describes the groups created with a role. Only the role
// group carries the role label. An org with external users also has the
// group that takes them in.
// NATIVE RG01-RG03 user_role_generated_groups.json anonymous and saved 62.0, 67.0, 68.0
// NATIVE sharing_grants/org.tsv JgTShares, an org with Communities, istest 50.0, 62.0, 67.0, 68.0
func RoleGroups(org *OrgState, role Record) []Record {
	groups := []Record{
		{Object: "Group", Fields: map[string]Value{"RelatedId": IDValue(role.ID), "Type": StringValue("Role"), "Name": StringValue(role.Fields["Name"].String)}},
		{Object: "Group", Fields: map[string]Value{"RelatedId": IDValue(role.ID), "Type": StringValue("RoleAndSubordinatesInternal")}},
	}
	if org.HasFeatureReadOnly("Communities") || org.HasFeatureReadOnly("NetworksEnabled") {
		groups = append(groups, Record{Object: "Group", Fields: map[string]Value{"RelatedId": IDValue(role.ID), "Type": StringValue("RoleAndSubordinates")}})
	}
	return groups
}
