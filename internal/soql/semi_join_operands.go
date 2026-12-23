package soql

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// SemiJoinOperandField removes a current-object qualifier, not a relationship
// traversal. Root aliases are already resolved by the parser. Captured standard
// and custom reference operands use this same one-level form.
func SemiJoinOperandField(objectName, field string) string {
	prefix, leaf, dotted := strings.Cut(field, ".")
	if dotted && !strings.Contains(leaf, ".") && strings.EqualFold(prefix, objectName) {
		return leaf
	}
	return field
}

// SemiJoinFieldTypeMessage is the error for a semi-join that selects a field
// that holds no record Id. An inline query reports it without an excerpt.
// NATIVE soql_access_mode_order/org.tsv aSemiType, dSemiType anonymous 50.0-68.0
func SemiJoinFieldTypeMessage(field string) string {
	return "semi join sub selects can only query id fields, cannot use: '" + field + "'"
}

// SemiJoinSameObjectMessage is the error for a semi-join on the object of the
// query around it.
const SemiJoinSameObjectMessage = "The inner and outer selects should not be on the same object type"

// SemiJoinInnerObjectMessage is the error for a semi-join on an object that
// cannot be its inner query.
// NATIVE semi_join_targets/org.tsv tkO, tkW anonymous 50.0, 60.0-62.0, 67.0, 68.0
func SemiJoinInnerObjectMessage(object string) string {
	return "Entity '" + object + "' is not supported for semi join inner selects"
}

// SemiJoinOpenTargets reports a reference to so many objects that custom
// objects can be among them, which no catalog lists: an activity's WhatId, the
// parent of an attachment, the record of an approval.
// NATIVE semi_join_targets/org.tsv attP, evW, fiP, piT, taE anonymous 50.0, 60.0-62.0, 67.0, 68.0
func SemiJoinOpenTargets(targets []string) bool { return len(targets) > 3 }

// SemiJoinShapeTargets returns the objects a semi-join adds to the described
// targets of a field. A group of a territory points to the territory; the field
// describes that target only in an org with territory management, and elsewhere
// a query of Territory2 fails before its targets are compared.
// NATIVE semi_join_territory/org.tsv aTerr, dTerr, aTerrRev, dTerrRev, aAcc, dAcc, aDesc anonymous 50.0, 62.0, 67.0, 68.0
func SemiJoinShapeTargets(objectName, field string) []string {
	if strings.EqualFold(objectName, "Group") && strings.EqualFold(field, "RelatedId") {
		return []string{"territory2"}
	}
	return nil
}

// SemiJoinInnerPathMessage is the error for a semi-join that selects a field
// through a relationship.
// NATIVE soql_access_mode_order/org.tsv PathId, PathName, PathDeep anonymous 50.0-68.0
func SemiJoinInnerPathMessage(field string) string {
	return "The inner select field '" + field + "' cannot have more than one level of relationships"
}

// SemiJoinTargetMessage is the error for a semi-join whose field points to
// another object than the operand on its left.
// NATIVE soql_access_mode_order/org.tsv TypeWrongTarget, TypeOwnId anonymous 50.0-68.0
func SemiJoinTargetMessage(field, operand string) string {
	return "The selected field '" + field + "' in the subquery and the left operand field in the where expression in the outer query '" + operand + "' should point to the same object type"
}

// SemiJoinOperandRejection shares the captured outer-operand contract with
// inline semantics. Unknown columns and deeper paths keep ordinary validation.
// Relationship and reference facts must come from schema, never field names.
func SemiJoinOperandRejection(objectName, operand string, knownField, reference, relationship bool) *QueryError {
	field := SemiJoinOperandField(objectName, operand)
	if prefix, leaf, dotted := strings.Cut(field, "."); dotted {
		if prefix == "" || leaf == "" || strings.Contains(leaf, ".") {
			return nil
		}
		message := MissingRelationshipMessage(prefix, "field path")
		if relationship {
			message = "The left operand '" + operand + "' cannot have more than one level of relationships"
		}
		return &QueryError{Message: message, Err: fmt.Errorf("soql: %s", message)}
	}
	if knownField && !reference && !strings.EqualFold(field, "Id") {
		message := "The left operand field in the where expression for outer query should be an id field, cannot use: '" + operand + "'"
		return &QueryError{Message: message, Err: fmt.Errorf("soql: %s", message)}
	}
	return nil
}

// IsSemiJoinOperandMessage reports a message of SemiJoinOperandRejection.
func IsSemiJoinOperandMessage(message string) bool {
	return strings.HasPrefix(message, "The left operand ") || strings.HasPrefix(message, "Didn't understand relationship ")
}

func semiJoinRuntimeOperandRejection(org storage.OrgState, objectName string, definition storage.ObjectDefinition, operand string) *QueryError {
	field := SemiJoinOperandField(objectName, operand)
	_, metadata, known := storage.ResolveFieldDefinition(definition, org.Namespace, field)
	if !known {
		metadata, known = fieldDefinitionsForReferenceField(definition, field)
	}
	prefix, _, dotted := strings.Cut(field, ".")
	relationship := dotted && len(matchingParentRelations(org.Namespace, definition, prefix)) != 0
	return SemiJoinOperandRejection(objectName, operand, known, metadata.Type == storage.FieldReference && len(metadata.ReferenceTo) > 0, relationship)
}

// SemiJoinMissingRelationshipLeafRejection identifies the captured positive
// join whose one-hop parent path has an unknown leaf. The VM decides source-API
// precedence over ordinary column validation. Existing fields, unknown parents,
// anti-joins and deeper/polymorphic paths keep ordinary validation.
func SemiJoinMissingRelationshipLeafRejection(org storage.OrgState, query Query) *QueryError {
	objectName, ok := storage.ResolveObjectName(org, query.Object)
	if !ok {
		return nil
	}
	definition := org.Objects[objectName].Definition
	var walk func(*Condition) *QueryError
	walk = func(condition *Condition) *QueryError {
		if condition == nil {
			return nil
		}
		if condition.Subquery != nil && strings.EqualFold(condition.Op, "IN") && len(condition.Subquery.Fields) == 1 && strings.EqualFold(condition.Subquery.Fields[0], "Id") {
			field := SemiJoinOperandField(objectName, condition.Field)
			prefix, leaf, dotted := strings.Cut(field, ".")
			if dotted && !strings.Contains(leaf, ".") {
				relations := matchingParentRelations(org.Namespace, definition, prefix)
				if len(relations) == 1 && !relations[0].Polymorphic && len(relations[0].ParentObjects) == 1 {
					parentName, knownParent := storage.ResolveObjectName(org, relations[0].ParentObjects[0])
					if knownParent && !fieldKnown(org, org.Objects[parentName].Definition, leaf) {
						return semiJoinRuntimeOperandRejection(org, objectName, definition, condition.Field)
					}
				}
			}
		}
		for i := range condition.And {
			if rejection := walk(&condition.And[i]); rejection != nil {
				return rejection
			}
		}
		for i := range condition.Or {
			if rejection := walk(&condition.Or[i]); rejection != nil {
				return rejection
			}
		}
		return nil
	}
	return walk(query.Where)
}
