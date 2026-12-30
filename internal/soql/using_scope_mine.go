package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// ExecutionContext contains actor state that must not be stored in parsed query
// or schema caches. An omitted actor keeps owned-record Mine queries unsupported.
type ExecutionContext struct {
	// OrderedGroupFields validates expanded standard fields in describe order.
	OrderedGroupFields bool
	APIVersion         string
	Language           string
	// ScratchUngrantedRecordTypes: formulas read scratch-ungranted record
	// types as unavailable (the caller's Apex chain is at a captured API).
	ScratchUngrantedRecordTypes bool
	// RESTProjection builds nested parent records and retains selected nulls.
	RESTProjection bool
	// RollupTotalFirst returns the grand total of an unordered one-field
	// ROLLUP before its groups, as the REST query routes do.
	RollupTotalFirst bool
	// CommittedQueryPopulation indicates that the candidate records reflect
	// the committed population used to choose a name-index or table scan.
	CommittedQueryPopulation bool
	// IsolatedTestQuery identifies a saved Database.query against test data.
	IsolatedTestQuery bool
	// SeparateRelationshipIDs keeps parent identity out of projected fields.
	SeparateRelationshipIDs bool
	// SourceRecordIDs restricts a query handle refresh to its captured storage keys.
	SourceRecordIDs []storage.ID
	// Locale is the user's LocaleSidKey for collation and field case rules.
	Locale         string
	textComparator *textComparator
	// singleParentLookup lets a child range use the selected parent's foreign
	// key bucket when an equality lookup resolved to a single parent.
	singleParentLookup bool
	// FormatDatetime renders a stored Datetime for FORMAT() in the user's
	// time zone and locale.
	FormatDatetime       func(text string) (string, bool)
	UserID               storage.ID
	FormulaUserID        storage.ID
	PermissionUserFields map[string]storage.Value
	// SetupUserID selects hierarchy settings without changing query-scope behavior.
	SetupUserID            storage.ID
	UserRecordAccess       func(objectName string, record storage.Record) storage.Record
	NestedUserRecordAccess func(objectName string, record storage.Record) storage.Record
	ChildRecordVisible     func(objectName string, record storage.Record) bool
	// ParentVisible answers for a parent whose fields the query returns; nil
	// shows every parent.
	ParentVisible      func(objectName string, record storage.Record) bool
	ChildFieldReadable func(objectName, field string) bool
	// HidesSetLicenses is for a test without SeeAllData, see setLicenseHidden.
	HidesSetLicenses bool
	// NullNameColumns is for a query in user mode: a column of Name that comes
	// from a user is null behind any other record, see NameColumnOfUser.
	NullNameColumns bool
	// CatalogFieldReadable checks the underlying field when projecting calculated
	// custom fields through EntityDefinition.Fields under Apex secure defaults.
	CatalogFieldReadable func(objectName, fieldName string) bool
	// AdditionalChildLookup enables implicit lookup projection on other query routes.
	AdditionalChildLookup func(objectName, field string, hasCasingVariant bool) bool
	WindowRecordVisible   func(objectName string, record storage.Record) bool
	// SemiJoinFilter chooses the inner object's sharing filter for IN and NOT IN.
	SemiJoinFilter func(Query) func(storage.Record) bool
	// RecordVisible filters the matching records of the queried object itself,
	// before windows and aggregates; subqueries and child queries keep theirs.
	RecordVisible func(record storage.Record) bool
	// OwnerVisible answers for RecordVisible where the owner and the Id are
	// enough; known is false where they are not.
	OwnerVisible func(owner, id storage.ID) (visible, known bool)
	// AttachmentViewSourceVisible applies backing record privacy even to system-mode views.
	AttachmentViewSourceVisible func(objectName string, record storage.Record) bool
}

func (c ExecutionContext) formulaUserID() storage.ID {
	if c.FormulaUserID != "" {
		return c.FormulaUserID
	}
	return c.UserID
}

func (context ExecutionContext) formulaActor() storage.ID {
	if context.SetupUserID != "" {
		return context.SetupUserID
	}
	return context.UserID
}

func usingScopeOwnerFilter(definition storage.ObjectDefinition, scope string, context ExecutionContext) (string, storage.ID, error) {
	if scope == "" || strings.EqualFold(scope, "everything") {
		return "", "", nil
	}
	unsupported := func() (string, storage.ID, error) {
		return "", "", unsupportedSOQLErrorf("USING SCOPE %s is not supported by the local SOQL runtime", scope)
	}
	if !strings.EqualFold(scope, "mine") {
		return unsupported()
	}
	ownerField, found := storage.ResolveFieldName(definition, "", "OwnerId")
	if !found {
		// Owned observations cover User's ownerless scope independently of
		// owned objects; other ownerless object kinds remain unobserved.
		if strings.EqualFold(definition.APIName, "User") {
			return "", "", nil
		}
		return unsupported()
	}
	field := definition.Fields[ownerField]
	if field.Type != storage.FieldReference || context.UserID == "" {
		return unsupported()
	}
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "User") {
			return ownerField, context.UserID, nil
		}
	}
	return unsupported()
}
