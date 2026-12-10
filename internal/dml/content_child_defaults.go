package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A private-on-records file can be shared directly with a viewer. The
// supported visibility depends on the linked entity and internal User sharing.
// See private_file_link_visibility at APIs 62, 67 and 68.
func (e *Engine) validatePrivateFileLinkInsert(link storage.Record) error {
	visibility, _ := link.GetField("Visibility")
	if visibility.String != "InternalUsers" && visibility.String != "SharedUsers" {
		return nil
	}
	api := e.SourceAPIVersion
	if api == "" {
		api = e.Org.APIVersion
	}
	share, _ := link.GetField("ShareType")
	if (api != "62.0" && api != "67.0" && api != "68.0") || share.String != "V" || e.Org.HasFeature("Communities") || e.Org.HasFeature("NetworksEnabled") {
		return nil
	}
	documentID, _ := link.GetField("ContentDocumentId")
	document, live := e.liveRecord("ContentDocument", idFromStorageValue(documentID))
	if !live {
		return nil
	}
	privacy, _ := contentDocumentPrivacy(e.Org, document)
	if privacy.String != "P" {
		return nil
	}
	linked, _ := link.GetField("LinkedEntityId")
	entityID := idFromStorageValue(linked)
	if _, live := e.liveRecord("User", entityID); live {
		if visibility.String == "SharedUsers" {
			if strings.EqualFold(e.Org.Objects["User"].Definition.SharingModel, "Private") {
				return nil
			}
			return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"Visibility"},
				"You cannot create a link with SharedUsers visibility since User Sharing for internal users is not private.")
		}
	} else if _, live := e.liveRecord("Account", entityID); !live {
		return nil
	}
	return dmlErrorf("INVALID_FIELD_FOR_INSERT_UPDATE", []string{"Visibility"},
		"Visibility %s is not permitted for this linked record.", visibility.String)
}

// REVERSE/TWO/FIELDS/ACCOUNT_TWO: viewer links inserted with omitted Visibility
// to Account or an ordinary custom record query back as AllUsers at 62/67/68.
// Explicit values/nulls, other shares, parents and insert failures keep their path.
func (e *Engine) applyContentChildLinkDefaults(objectName string, record *storage.Record) {
	if e == nil || e.Org == nil || record == nil || !strings.EqualFold(objectName, "ContentDocumentLink") {
		return
	}
	if _, present := record.GetField("Visibility"); present || record.HasExplicitNull("Visibility") {
		return
	}
	share, present := record.GetField("ShareType")
	if !present || share.Kind != storage.ValueString || share.String != "V" {
		return
	}
	linked, _ := record.GetField("LinkedEntityId")
	document, _ := record.GetField("ContentDocumentId")
	parentID, documentID := idFromStorageValue(linked), idFromStorageValue(document)
	if parentID == "" || documentID == "" {
		return
	}
	_, doc, found := storage.LookupRecordByID(e.Org.Objects["ContentDocument"].Records, documentID)
	if !found || doc.System.IsDeleted {
		return
	}
	for _, object := range e.Org.Objects {
		definition := object.Definition
		if !strings.EqualFold(definition.APIName, "Account") &&
			(!strings.HasSuffix(strings.ToLower(definition.APIName), "__c") || storage.IsCustomSettingDefinition(definition)) {
			continue
		}
		_, parent, found := storage.LookupRecordByID(object.Records, parentID)
		if found && !parent.System.IsDeleted {
			record.Fields["Visibility"] = storage.StringValue("AllUsers")
			return
		}
	}
}
