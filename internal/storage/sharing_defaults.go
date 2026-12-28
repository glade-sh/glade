package storage

import "strings"

// Developer scratch defaults from standard_object_sharing and
// entity_sharing_models. The CASE174 matrix shows public read and edit for
// non-owners with the corresponding CRUD grants in a default scratch org.
// Explicit models always take precedence over these defaults.
var standardObjectDefaultSharingModels = map[string]string{
	"account":     "ReadWrite",
	"asset":       "ReadWrite",
	"case":        "ReadWriteTransfer",
	"contact":     "ControlledByParent",
	"contract":    "ReadWrite",
	"opportunity": "ReadWrite",
	"order":       "ReadWrite",
	"pricebook2":  "ReadWrite",
}

func StandardObjectDefaultSharingModel(objectName string) string {
	return standardObjectDefaultSharingModels[strings.ToLower(strings.TrimSpace(objectName))]
}

// StandardOwnerRules reports the standard objects with captured owner rules.
// NATIVE owner_standard_sharing/org.tsv, private defaults.
func StandardOwnerRules(object string) bool {
	switch object {
	case "Account", "Case", "Contact", "Lead", "Opportunity":
		return true
	}
	return false
}
