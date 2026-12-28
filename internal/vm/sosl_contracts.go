package vm

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

// A direct Datetime field > a null Datetime variable matched every candidate
// (including null fields); a literal null instead raises "invalid operator".
// Do not infer other operators, scalar types or compound predicates.
func (vm *VM) hasSOSLNullDatetimeBind(source sosl.Query) bool {
	if len(source.Returning) != 1 {
		return false
	}
	spec := source.Returning[0]
	cond := spec.Where
	if cond == nil || cond.Operator != ">" || cond.Not || cond.Bind == "" || !strings.EqualFold(vm.declaredReceiverType(cond.Bind), "Datetime") {
		return false
	}
	_, field, ok := vm.sObjectFieldDefinition(spec.Object, cond.Field)
	return ok && field.Type == storage.FieldDateTime
}

func markSOSLNullDatetimeBind(expanded *sosl.Query) bool {
	if len(expanded.Returning) != 1 {
		return false
	}
	cond := expanded.Returning[0].Where
	if cond == nil || !cond.ValueIsNull || cond.Operator != ">" {
		return false
	}
	// Retain the field for permission/reference checks; the filter itself is
	// absent when applying the captured bound-null comparison to records.
	cond.NullDatetimeBound = true
	return true
}

// Metadata errors are checked before candidate filtering, including empty
// results. SOSL shares SELECT's field and relationship resolver.
func (vm *VM) validateSOSLSelections(query sosl.Query, original *sosl.Query) error {
	metadataVM := vm.soslMetadataVM(query)
	if query.Limit.HasValue && query.Limit.Value > 2000 {
		return newExceptionError("QueryException", "maximum limit of search results is 2000")
	}
	mixedEntitySearch := len(query.Returning) > 1 && slices.ContainsFunc(query.Returning, func(group sosl.ReturningObject) bool {
		return strings.EqualFold(group.Object, "EntityDefinition")
	})
	for returningIndex, spec := range query.Returning {
		specVM := metadataVM
		major, versionKnown := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
		capturedSOSL := versionKnown && major >= 62 && major <= 68
		if versionKnown && major >= 50 && major < 62 {
			// These objects were also probed at every older API in the batch.
			switch strings.ToLower(spec.Object) {
			case "aifeatureextractor", "airesearchpromptresult", "aiscoringstatusevent":
				capturedSOSL = true
			}
		}
		if metadataVM.Org != nil && !capturedSOSL {
			for name, definition := range metadataVM.Org.StandardSpreadHiddenDefinitions {
				if !strings.EqualFold(name, spec.Object) {
					continue
				}
				if _, exists := metadataVM.Org.Objects[name]; exists {
					break
				}
				// Outside the captured SOSL versions, validate against the
				// exact definition removed from the eager org.
				org := metadataVM.Org.CloneObjectsShallow(1)
				org.Objects[name] = storage.ObjectState{Definition: definition.Clone()}
				specVM = New(nil)
				specVM.Org = &org
				break
			}
		}
		if spec.Limit.HasValue {
			if spec.Limit.Value < 0 {
				return newExceptionError("QueryException", "Limit must be a non-negative value")
			}
			if spec.Limit.Value > 2000 {
				return newExceptionError("QueryException", "Maximum entity limit is 2000")
			}
		}
		if spec.Offset.HasValue && (spec.Offset.Value < 0 && !spec.EmptyNegativeOffset || spec.Offset.Value > 2000) {
			return newExceptionError("SearchException", "SOSL offset should be between 0 and 2000")
		}
		fields := make([]string, 0, len(spec.Fields))
		seen := map[string]bool{}
		for _, field := range spec.Fields {
			key := strings.ToLower(field.Field)
			if field.Func == "" {
				if seen[key] {
					return newExceptionError("QueryException", "duplicate field selected: "+field.Field)
				}
				seen[key] = true
			}
		}
		if _, stored := specVM.Org.Objects["SiteDetail"]; !stored && strings.EqualFold(spec.Object, "SiteDetail") {
			// Validate the virtual object's fields without adding derived rows to the search store.
			specVM = &VM{Org: storage.SiteDetailReadView(specVM.Org)}
		}
		object, ok := specVM.resolveObjectName(spec.Object)
		if !ok {
			return newExceptionError("QueryException", soslMissingObjectMessage(spec.Object))
		}
		// Validate each referenced field once. Function projections may refer
		// to a field already selected plainly or by another function.
		validated := map[string]bool{}
		for _, field := range spec.Fields {
			key := strings.ToLower(field.Field)
			// In an EntityDefinition search the Account group validates this
			// projection against its own schema.
			if mixedEntitySearch && object == "Account" && key == "qualifiedapiname" {
				if _, ok := storage.ResolveQueryFieldName(specVM.Org, specVM.Org.Objects[object].Definition, field.Field); !ok {
					return newExceptionError("QueryException", soql.MissingColumnMessage(field.Field, object))
				}
			}
			if !validated[key] {
				fields = append(fields, field.Field)
				validated[key] = true
			}
		}
		selection := soql.Query{Object: object, Fields: fields, Where: soslSelectionCondition(spec.Where)}
		for _, order := range spec.OrderBy {
			selection.Order = append(selection.Order, soql.OrderSpec{Field: order.Field, Desc: order.Desc, Nulls: order.Nulls})
		}
		definition := specVM.Org.Objects[object].Definition
		org := *specVM.Org
		if !vm.newRefusals() {
			definition, org = definition.ForEarlierCallers(), vm.soqlExecutionOrgState(org)
		}
		if err := soql.ValidateReferences(org, definition, selection); err != nil {
			// A disabled search precedes the invalid column diagnostic.
			if !definition.EnableSearch && hasSuffixFold(object, "__c") && definition.SharingModel != "" {
				return newExceptionError("QueryException", "entity type "+object+" does not support search")
			}
			message := err.Error()
			var queryErr *soql.QueryError
			if errors.As(err, &queryErr) {
				message = queryErr.Message
			}
			return newExceptionError("QueryException", message)
		}
		var check func(*soql.Condition, *sosl.Condition) error
		check = func(condition *soql.Condition, source *sosl.Condition) error {
			if condition == nil {
				return nil
			}
			for i := range condition.And {
				var childSource *sosl.Condition
				if source != nil && i < len(source.And) {
					childSource = &source.And[i]
				}
				if err := check(&condition.And[i], childSource); err != nil {
					return err
				}
			}
			for i := range condition.Or {
				var childSource *sosl.Condition
				if source != nil && i < len(source.Or) {
					childSource = &source.Or[i]
				}
				if err := check(&condition.Or[i], childSource); err != nil {
					return err
				}
			}
			if condition.Op == "IN" || condition.Op == "NOT IN" {
				definition := specVM.Org.Objects[object].Definition
				if name, ok := storage.ResolveQueryFieldName(specVM.Org, definition, condition.Field); ok {
					if field := definition.Fields[name]; field.Filterable != nil && !*field.Filterable {
						return nil // No native rows for unfilterable-field IN precedence.
					}
				}
				// Only numeric list literals have native type-rejection rows.
				// Preserve the existing treatment of other list member types.
				literal := *condition
				literal.Values = nil
				if source != nil {
					// Read literals before expansion: a null or collection bind
					// can change the number and positions of expanded members.
					for _, value := range soslSelectionCondition(source).Values {
						if value.Kind == storage.ValueInteger || value.Kind == storage.ValueDecimal {
							literal.Values = append(literal.Values, value)
						}
					}
				}
				if len(literal.Values) == 0 {
					return nil
				}
				return specVM.validateSOQLSelectionLiteral(object, &literal)
			}
			return specVM.validateSOQLSelectionLiteralSource(object, condition, source != nil && source.Bind == "")
		}
		var source *sosl.Condition
		if original != nil && returningIndex < len(original.Returning) {
			source = original.Returning[returningIndex].Where
		}
		if err := check(selection.Where, source); err != nil {
			return err
		}
	}
	return nil
}

// A bare anonymous VM still has standard schema. Use definitions only, leaving
// its record store absent so this validation cannot manufacture search results.
// Attached orgs retain their own custom schema and enabled features.
func (vm *VM) soslMetadataVM(query sosl.Query) *VM {
	if vm.Org != nil {
		return vm
	}
	org := storage.NewOrgState()
	for _, spec := range query.Returning {
		if definition, ok := storage.StandardObjectDefinition(spec.Object); ok {
			org.Objects[definition.APIName] = storage.ObjectState{Definition: definition}
		}
	}
	return &VM{Org: &org}
}

func soslMissingObjectMessage(name string) string {
	return "sObject type '" + strings.ToLower(name) + "' is not supported. If you are attempting to use a custom object, be sure to append the '__c' after the entity name. Please reference your WSDL or the describe call for the appropriate names."
}

func soslAccessLevel(mode string) Value {
	level := Object("AccessLevel")
	level.Text = mode
	return level
}

func soslLiteralTermEnd(raw string) int {
	start := len(raw) - len(strings.TrimLeft(raw, " \t\r\n"))
	if len(raw)-start < 4 || !strings.EqualFold(raw[start:start+4], "FIND") {
		return 0
	}
	start += 4
	for start < len(raw) && strings.ContainsRune(" \t\r\n", rune(raw[start])) {
		start++
	}
	if start >= len(raw) || (raw[start] != '{' && raw[start] != '\'') {
		return 0
	}
	closing := byte('\'')
	if raw[start] == '{' {
		closing = '}'
	}
	for i := start + 1; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) {
			i++
			continue
		}
		if raw[i] == closing {
			if closing == '\'' && i+1 < len(raw) && raw[i+1] == '\'' {
				i++
				continue
			}
			return i + 1
		}
	}
	return 0
}

func soslSelectionCondition(condition *sosl.Condition) *soql.Condition {
	if condition == nil {
		return nil
	}
	out := &soql.Condition{Field: condition.Field, Op: condition.Operator, Not: condition.Not}
	for i := range condition.And {
		out.And = append(out.And, *soslSelectionCondition(&condition.And[i]))
	}
	for i := range condition.Or {
		out.Or = append(out.Or, *soslSelectionCondition(&condition.Or[i]))
	}
	switch {
	case condition.ValueIsNull:
		out.Value = storage.NullValue()
	case condition.Bind != "":
		out.Value = storage.StringValue(":" + condition.Bind)
	case condition.ValueQuoted:
		out.Value = storage.StringValue(condition.Value)
	default:
		if n, err := strconv.ParseInt(condition.Value, 10, 64); err == nil {
			out.Value = storage.IntegerValue(n)
		} else if _, err := strconv.ParseFloat(condition.Value, 64); err == nil {
			out.Value = storage.DecimalValue(condition.Value)
		} else {
			out.Value = storage.StringValue(condition.Value)
		}
	}
	for i, value := range condition.Values {
		literal := storage.StringValue(value)
		if condition.UnquotedValues[i] {
			if n, err := strconv.ParseInt(value, 10, 64); err == nil {
				literal = storage.IntegerValue(n)
			} else if _, err := strconv.ParseFloat(value, 64); err == nil {
				literal = storage.DecimalValue(value)
			}
		}
		out.Values = append(out.Values, literal)
	}
	return out
}

// Resolve the unfiltered lookup subquery once per search, before scanning its
// candidates. Only non-null lookups visible at the search's access level
// participate in Id membership (sosl_search_matrix dc_nested).
func (vm *VM) resolveSOSLSemiJoin(outer string, where *sosl.Condition, access Value) error {
	if where == nil || where.Subquery == nil || vm.Org == nil {
		return nil
	}
	inner := *where.Subquery
	object, ok := vm.resolveObjectName(inner.Object)
	if !ok {
		return newExceptionError("QueryException", soslMissingObjectMessage(inner.Object))
	}
	inner.Object = object
	field, definition, ok := storage.ResolveQueryFieldDefinition(vm.Org, vm.Org.Objects[object].Definition, inner.Fields[0])
	if !ok {
		return newExceptionError("QueryException", soql.MissingColumnMessage(inner.Fields[0], object))
	}
	parent, _ := vm.resolveObjectName(outer)
	if definition.Type != storage.FieldReference || !slices.ContainsFunc(definition.ReferenceTo, func(target string) bool {
		return strings.EqualFold(target, parent)
	}) {
		return unsupportedCallError("SOSL semi-join without a lookup to the returning object")
	}
	inner.Fields = []string{field}
	inner.SecurityMode = databaseAccessLevelSecurityMode(access)
	if err := vm.enforceSOQLSecurity(inner, accessLevelPermissionSetID(access)); err != nil {
		return err
	}
	state := vm.Org.Objects[object]
	sharing := vm.recordSharingApplies(access)
	reader := vm.currentUserID()
	for _, child := range state.Records {
		if child.System.IsDeleted || (sharing && !vm.userModeRecordVisible(object, child, reader)) {
			continue
		}
		if value, ok := child.GetField(field); ok && value.Kind != storage.ValueNull {
			where.Values = append(where.Values, storageValueIDText(value))
		}
	}
	return nil
}
