package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// userWithoutSharingRole reports a user whom no group, queue or share can name:
// one of the high volume licenses (Customer Community, External Identity).
func (e *Engine) userWithoutSharingRole(id storage.ID) bool {
	_, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, id)
	return found && strings.EqualFold(e.userTypeOf(user), "CspLitePortal")
}

func (e *Engine) userTypeOf(user storage.Record) string {
	userType, _ := user.GetField("UserType")
	if strings.TrimSpace(userType.String) == "" {
		profileID, _ := user.GetField("ProfileId")
		_, profile, _ := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, idFromStorageValue(profileID))
		userType, _ = profile.GetField("UserType")
	}
	return userType.String
}

// NATIVE high volume members sharing_grants/org.tsv JgTMembers cc ccl hv ext istest 50.0 62.0 67.0 68.0
// NATIVE account teams portal_role_groups/org.tsv:2-9 istest 50.0 62.0 67.0 68.0
func (e *Engine) validateSharedUser(record storage.Record) error {
	if e.Org == nil {
		return nil
	}
	if record.Object == "AccountTeamMember" && !e.EarlierRefusalsOnly {
		user, _ := record.GetField("UserId")
		if e.userWithoutSharingRole(idFromStorageValue(user)) {
			return dmlErrorf("OP_WITH_INVALID_USER_TYPE_EXCEPTION", nil, "Operation not valid for this user type")
		}
		return nil
	}
	if record.Object != "GroupMember" && e.Org.Objects[record.Object].Definition.Metadata["kind"] != "generatedShare" {
		return nil
	}
	value, _ := record.GetField("UserOrGroupId")
	id := idFromStorageValue(value)
	// NATIVE owner_rules_more/org.tsv:138-145. A queue cannot join a public group.
	if strings.HasPrefix(string(id), "00G") {
		if record.Object == "GroupMember" && !e.EarlierRefusalsOnly {
			parent, _ := record.GetField("GroupId")
			groups := e.Org.Objects["Group"].Records
			_, group, found := storage.LookupRecordByID(groups, idFromStorageValue(parent))
			_, member, ok := storage.LookupRecordByID(groups, id)
			if found && ok && !group.System.IsDeleted && !member.System.IsDeleted && strings.EqualFold(group.Fields["Type"].String, "Regular") && strings.EqualFold(member.Fields["Type"].String, "Queue") {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"UserOrGroupId"}, "field integrity exception: invalid group member")
			}
		}
		return nil
	}
	if id != "" && e.userWithoutSharingRole(id) {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"unknown"}, "field integrity exception: unknown (invalid user or group: %.15s)", id)
	}
	return nil
}

// Share rows have insertion constraints beyond the ordinary field checks.
func (e *Engine) validateShareInsert(record storage.Record) error {
	if e.Org == nil {
		return nil
	}
	if err := e.validateSharedUser(record); err != nil {
		return err
	}
	if record.Object == "CaseShare" {
		if !storage.IsManualShare(record) {
			return nil
		}
		model := strings.TrimSpace(e.Org.Objects["Case"].Definition.SharingModel)
		if model == "" {
			model = storage.StandardObjectDefaultSharingModel("Case")
		}
		if external, ok := e.externalRecipientCaseModel(record); ok {
			model = external
		}
		access, _ := record.GetField("CaseAccessLevel")
		var defaultLevel string
		switch strings.ToLower(model) {
		case "read", "readonly", "publicreadonly", "publicread":
			if access.String == "Read" {
				defaultLevel = "Read"
			}
		case "readwrite", "publicreadwrite", "readwritetransfer":
			if access.String == "Read" || access.String == "Edit" {
				defaultLevel = "Edit"
			}
		}
		if defaultLevel != "" {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"CaseAccessLevel"},
				"field integrity exception: CaseAccessLevel (trivial share level %s, for organization with default level %s)",
				access.String, defaultLevel)
		}
		return nil
	}
	if record.Object == "AccountShare" {
		reason, _ := record.GetField("RowCause")
		if reason.Kind == storage.ValueString && strings.TrimSpace(reason.String) != "" {
			if _, ok := storage.StandardPicklistValue(record.Object, "RowCause", reason.String); !ok {
				// api68_native/sharing-on and sharing-off capture the same rejection.
				return labeledRestrictedPicklistValueError("RowCause", storage.Field{Label: "Row Cause"}, reason.String)
			}
		}
		if access, _ := record.GetField("OpportunityAccessLevel"); access.String == "" && !e.EarlierRefusalsOnly {
			// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMsgTest left istest 50.0, 62.0, 67.0, 68.0
			return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"OpportunityAccessLevel"}, "missing required field: [OpportunityAccessLevel]")
		}
		return e.accountShareLevelError(record)
	}
	definition := e.Org.Objects[record.Object].Definition
	parentName := definition.Metadata["parentObject"]
	if definition.Metadata["kind"] != "generatedShare" || parentName == "" {
		return nil
	}
	access, hasAccess := record.GetField("AccessLevel")
	if hasAccess && access.Kind == storage.ValueString && access.String != "Read" && access.String != "Edit" && access.String != "All" {
		return managedShareStatusError("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST")
	}
	parent, hasParent := record.GetField("ParentId")
	parentID := idFromStorageValue(parent)
	if !hasParent || parent.Kind == storage.ValueNull || parentID == "" {
		return managedShareStatusError("FIELD_INTEGRITY_EXCEPTION")
	}
	user, hasUser := record.GetField("UserOrGroupId")
	userID := idFromStorageValue(user)
	if !hasUser || user.Kind == storage.ValueNull || userID == "" {
		// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMoreTest CusA istest 62.0
		return dmlErrorf("REQUIRED_FIELD_MISSING", []string{"UserOrGroupId"}, "Required fields are missing: [UserOrGroupId]")
	}
	if !hasAccess || access.Kind == storage.ValueNull || access.String == "" {
		return managedShareStatusError("REQUIRED_FIELD_MISSING")
	}
	reason, _ := record.GetField("RowCause")
	if reason.String == "Owner" {
		return managedShareStatusError("FIELD_INTEGRITY_EXCEPTION")
	}
	if access.String == "All" {
		return managedShareStatusError("INVALID_ACCESS_LEVEL")
	}
	if canonical, ok := storage.ResolveObjectName(*e.Org, parentName); ok && (reason.String == "" || reason.String == "Manual") {
		_, parentRecord, found := storage.LookupRecordByID(e.Org.Objects[canonical].Records, parentID)
		if found && storage.IDsEqual(parentRecord.System.OwnerID, userID) {
			return managedShareStatusError("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY")
		}
	}
	return nil
}

// The native managed-share rows capture status codes only. Use the captured
// code as the local failure message; native message and field payloads are
// unspecified. A nonempty message preserves the existing DML failure path.
func managedShareStatusError(code string) error {
	return dmlErrorf(code, nil, "%s", code)
}

// externalRecipientCaseModel is the default that a Case share to a Customer
// Community Plus or Partner user has to exceed: the external one, Private when
// the project declares none (apextest external_sharing/org.tsv, Case read, edit).
func (e *Engine) externalRecipientCaseModel(share storage.Record) (string, bool) {
	recipient, _ := share.GetField("UserOrGroupId")
	_, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, idFromStorageValue(recipient))
	if !found {
		return "", false
	}
	userType := e.userTypeOf(user)
	if !strings.EqualFold(userType, "PowerCustomerSuccess") && !strings.EqualFold(userType, "PowerPartner") {
		return "", false
	}
	if model := strings.TrimSpace(e.Org.Objects["Case"].Definition.ExternalSharingModel); model != "" {
		return model, true
	}
	return "Private", !e.Org.Metadata.ExternalSharingModelOff
}

// accountShareLevelError refuses a share of a public Account with a user that is
// below the sharing model or adds nothing to it. A share with a group or a role is
// saved.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMsgTest, ShPublicTest ShrR istest 50.0, 62.0, 67.0, 68.0
func (e *Engine) accountShareLevelError(share storage.Record) error {
	recipient, _ := share.GetField("UserOrGroupId")
	model := func(object string) string {
		return strings.ToLower(strings.TrimSpace(e.Org.Objects[object].Definition.SharingModel))
	}
	common := map[string]string{"read": "Read", "readwrite": "Edit"}[model("Account")]
	if common == "" || e.EarlierRefusalsOnly {
		return nil
	}
	_, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, idFromStorageValue(recipient))
	if userType := e.userTypeOf(user); !found || userType != "" && !strings.EqualFold(userType, "Standard") {
		return nil // An external user has a sharing model of his own.
	}
	level := func(object string) string {
		if access, _ := share.GetField(object + "AccessLevel"); access.String != "" {
			return access.String
		}
		return "None"
	}
	gives := false
	for _, child := range []string{"Opportunity", "Case", "Contact"} {
		if model(child) != "private" {
			return nil // No row has another model.
		}
		gives = gives || level(child) != "None"
	}
	account := level("Account")
	if account == common && gives || account != common && !(account == "Read" && common == "Edit") {
		return nil
	}
	return dmlErrorf("INVALID_ACCESS_LEVEL", nil, " (ACC_SHARE.ACC_ACCESS_LEVEL, ACC_SHARE.OPP_ACCESS_LEVEL, ACC_SHARE.CASE_ACCESS_LEVEL, ACC_SHARE.CON_ACCESS_LEVEL) (Account, Opportunity, Case Levels, Con Levels (%s, %s, %s, %s) are below organization levels (%s, None, None, None))",
		account, level("Opportunity"), level("Case"), level("Contact"), common)
}
