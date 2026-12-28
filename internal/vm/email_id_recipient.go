package vm

import (
	"net/mail"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Native single-recipient observations cover the current User and owned stored
// Account, Contact and Lead records. Keep other address and record shapes on
// their existing validation paths.
func (vm *VM) singleEmailIDRecipientValidation(message, address Value, singlePartialSend bool) (Value, bool) {
	if vm == nil || vm.Org == nil || address.Kind != ValueString ||
		len(message.Fields["toAddresses"].Coll.GetList()) != 1 ||
		len(message.Fields["ccAddresses"].Coll.GetList()) > 1 ||
		len(message.Fields["bccAddresses"].Coll.GetList()) != 0 ||
		emailFieldString(message, "targetObjectId") != "" {
		return Null, false
	}
	major, known := apexversion.Major(vm.emailSourceVersion())
	if !known || major < apexversion.MinSourceMajor || major >= 69 {
		return Null, false
	}
	if major < 62 && !vm.plainSingleEmailValidationCC(message, 1) {
		return Null, false
	}
	id := storage.ID(address.Text)
	if storage.ValidateID(id) != nil {
		return Null, false
	}
	objectName, known := vm.sObjectNameForID(address.Text)
	if !known {
		return Null, false
	}
	// G1-38 records the ordinary anonymous and named Account-ID outcomes
	// before API 62 for one message and the explicit false overload; the
	// g2p_email_recipients rows accept the current User and owned Contact and
	// Lead IDs there too.
	gateBlocked := major < 62 && vm.testContext == nil &&
		(!singlePartialSend || vm.currentTrigger || vm.currentAsyncKind != "" ||
			emailFieldString(message, "subject") == "" || emailFieldString(message, "plainTextBody") == "" ||
			!emailFieldBool(message, "saveAsActivity"))
	currentUserID := storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID))
	if !gateBlocked && strings.EqualFold(objectName, "User") && storage.IDsEqual(id, currentUserID) {
		return Null, true
	}
	// A User ID identifies the same running user across execution namespaces.
	// Other namespaced record-recipient shapes keep their existing validation.
	if vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" {
		return Null, false
	}
	if objectName != "Account" && objectName != "Contact" && objectName != "Lead" && objectName != "User" {
		return Null, false
	}
	var record storage.Record
	found := false
	if object, ok := vm.Org.Objects[objectName]; ok {
		_, record, found = storage.LookupRecordByID(object.Records, id)
	}
	if !found && !(strings.EqualFold(objectName, "User") && storage.IDsEqual(id, currentUserID)) {
		// Before 50.0 the Id is checked as an address, as in 0.5.4.
		if !vm.newRefusals() {
			return Null, false
		}
		// Native source50-68: a well-formed ID with no stored record is
		// reported as an invalid or inaccessible ID.
		validation := newSendEmailValidationError("ID is invalid or you do not have access to the record.", "INVALID_ID_FIELD", "")
		validation.Fields["fields"] = List(String("toAddresses"), String(address.Text))
		return validation, true
	}
	if gateBlocked || objectName == "User" || record.System.IsDeleted || !storage.IDsEqual(record.System.OwnerID, currentUserID) {
		return Null, false
	}
	if objectName != "Account" {
		email, present := record.GetField("Email")
		if present && email.Kind == storage.ValueString {
			if _, err := mail.ParseAddress(email.String); err == nil {
				return Null, true
			}
			return Null, false
		}
		// NATIVE a Contact or Lead without an email returns INVALID_ID_FIELD
		// g2p_email_masked_ids/org.tsv:38 anonymous 50.0
		if (objectName != "Contact" && objectName != "Lead") || present && email.Kind != storage.ValueNull {
			return Null, false
		}
	}
	validation := newSendEmailValidationError("ID is invalid or you do not have access to the record.", "INVALID_ID_FIELD", "")
	validation.Fields["fields"] = List(String("toAddresses"), String(address.Text))
	return validation, true
}

func (vm *VM) emailSourceVersion() string {
	if vm.currentMethod.APIVersion != "" {
		return vm.currentMethod.APIVersion
	}
	return vm.Org.APIVersion
}

// The anonymous sender probes both sent a single plain-text message with one
// To address, no copies, and no template.
func (vm *VM) anonymousPlainEmail(message Value) bool {
	return vm.inTopLevelAnonymousSource() && vm.currentAsyncKind == "" &&
		vm.plainSingleEmailValidation(message) &&
		len(message.Fields["toAddresses"].Coll.GetList()) == 1 && orgWideEmailBaseShape(message) && orgWideEmailPlainBody(message)
}

func (vm *VM) plainSingleEmailValidation(message Value) bool {
	return vm.plainSingleEmailValidationCC(message, 0)
}

// plainSingleEmailValidationCC allows up to maxCC synthetic CC addresses.
func (vm *VM) plainSingleEmailValidationCC(message Value, maxCC int) bool {
	if vm == nil || vm.Org == nil || message.Type != "Messaging.SingleEmailMessage" ||
		vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" ||
		len(message.Fields["ccAddresses"].Coll.GetList()) > maxCC || len(message.Fields["bccAddresses"].Coll.GetList()) != 0 ||
		emailFieldString(message, "templateId") != "" || emailFieldString(message, "whatId") != "" {
		return false
	}
	major, known := apexversion.Major(vm.emailSourceVersion())
	return known && major >= 50 && major <= 68
}

// A current-User target with the default activity flag has a distinct native
// error from the accepted current-User ID in toAddresses.
func (vm *VM) currentUserTargetActivityValidation(message Value, partialSend, singlePartialSend bool) Value {
	previouslyCovered := vm.plainSingleEmailValidation(message) && len(message.Fields["toAddresses"].Coll.GetList()) == 0
	sender := emailFieldString(message, "orgWideEmailAddressId")
	capturedSenderTarget := partialSend && strings.HasPrefix(sender, "0D2") &&
		len(message.Fields["toAddresses"].Coll.GetList()) == 1 && emailFieldString(message, "templateId") == "" &&
		vm.capturedOrgWideEmailContext() && validateApexID(sender) == nil && vm.capturedOrgWideEmailShape(message)
	withoutSender := singlePartialSend && sender == "" && vm.anonymousPlainEmail(message)
	if !previouslyCovered && !capturedSenderTarget && !withoutSender {
		return Null
	}
	if !emailFieldBool(message, "saveAsActivity") || !emailFieldBool(message, "treatTargetObjectAsRecipient") {
		return Null
	}
	target := storage.ID(emailFieldString(message, "targetObjectId"))
	current := storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID))
	if target == "" || !storage.IDsEqual(target, current) {
		return Null
	}
	validation := newSendEmailValidationError("saveAsActivity must be false when sending mail to users.", "INVALID_SAVE_AS_ACTIVITY_FLAG", string(target))
	validation.Fields["fields"] = List(String("saveAsActivity"), String("true"))
	return validation
}

// The sender, template and activity outcomes in absent_org_wide_email span APIs 50–68.
func (vm *VM) capturedOrgWideEmailContext() bool {
	if vm == nil || vm.Org == nil || vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" {
		return false
	}
	major, known := apexversion.Major(vm.emailSourceVersion())
	return known && major >= 50 && major <= 68
}

// The sender rows cover a single explicit recipient, with an optional current
// user target, and an active-template send to the current user. Other message
// shapes keep their previous validation behavior.
func (vm *VM) capturedOrgWideEmailShape(message Value) bool {
	if len(message.Fields["ccAddresses"].Coll.GetList()) != 0 || len(message.Fields["bccAddresses"].Coll.GetList()) != 0 || !orgWideEmailBaseShape(message) {
		return false
	}
	target := storage.ID(emailFieldString(message, "targetObjectId"))
	template := emailFieldString(message, "templateId")
	toCount := len(message.Fields["toAddresses"].Coll.GetList())
	if toCount == 1 {
		if !orgWideEmailPlainBody(message) {
			return false
		}
		if target == "" {
			if template != "" {
				if !strings.HasPrefix(template, "00X") || validateApexID(template) != nil {
					return false
				}
				if _, found := vm.emailTemplateByID(template); found {
					return false
				}
			}
			return true
		}
	}
	current := storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID))
	if target == "" || !storage.IDsEqual(target, current) {
		return false
	}
	return (toCount == 1 && template == "") || (toCount == 0 && template != "" &&
		emailFieldString(message, "subject") == "" && emailFieldString(message, "plainTextBody") == "" &&
		!emailFieldBool(message, "saveAsActivity"))
}

// The empty-catalog rows cover anonymous CC or BCC and a future send
// drained by a named test (g2p_email/org.tsv:156-269, APIs 50–68).
func (vm *VM) capturedEmptyOrgWideEmailShape(message Value) bool {
	if vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" {
		return false
	}
	major, known := apexversion.Major(vm.emailSourceVersion())
	if !known || major < 50 || major > 68 || emailFieldString(message, "targetObjectId") != "" ||
		emailFieldString(message, "templateId") != "" {
		return false
	}
	cc := len(message.Fields["ccAddresses"].Coll.GetList())
	bcc := len(message.Fields["bccAddresses"].Coll.GetList())
	anonymousCopy := vm.inTopLevelAnonymousSource() && vm.currentAsyncKind == "" && cc+bcc == 1
	testFuture := vm.testContext != nil && vm.testContext.StopDraining && vm.currentAsyncKind == "Future" &&
		methodHasModifier(vm.currentMethod.Modifiers, "future") && !vm.currentTrigger && cc+bcc == 0
	return (anonymousCopy || testFuture) && len(message.Fields["toAddresses"].Coll.GetList()) == 1 && orgWideEmailBaseShape(message) && orgWideEmailPlainBody(message)
}

func orgWideEmailBaseShape(message Value) bool {
	if message.Type != "Messaging.SingleEmailMessage" || emailFieldString(message, "whatId") != "" {
		return false
	}
	for _, field := range []string{"replyTo", "senderDisplayName", "charset", "inReplyTo", "references", "templateName", "emailPriority", "unsubscribeComment"} {
		if emailFieldString(message, field) != "" {
			return false
		}
	}
	for _, field := range []string{"fileAttachments", "entityAttachments", "documentAttachments", "targetObjectIds", "unsubscribeUrls"} {
		if len(message.Fields[field].Coll.GetList()) != 0 {
			return false
		}
	}
	for _, field := range []string{"treatBodiesAsTemplate", "bccSender", "oneClickPost", "userMail"} {
		if emailFieldBool(message, field) {
			return false
		}
	}
	if message.Fields["customHeaders"].Kind != ValueNull || !emailFieldBool(message, "treatTargetObjectAsRecipient") ||
		!emailFieldBool(message, "useSignature") || emailFieldString(message, "optOutPolicy") != "SEND" ||
		emailFieldString(message, "htmlBody") != "" {
		return false
	}
	return true
}

func orgWideEmailPlainBody(message Value) bool {
	return emailFieldString(message, "subject") != "" && emailFieldString(message, "plainTextBody") != "" &&
		emailFieldBool(message, "saveAsActivity")
}
