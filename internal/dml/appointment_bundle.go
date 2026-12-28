package dml

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	bundleConfigObject materializedDMLObject = "ApptBundleConfig"
	bundlePolicyObject materializedDMLObject = "ApptBundlePolicy"
)

// validateBundlePolicyNumbers checks the numeric limits of a bundle policy.
func (e *Engine) validateBundlePolicyNumbers(record storage.Record) error {
	if materializedDMLObject(record.Object) != bundlePolicyObject {
		return nil
	}
	if limit, _ := record.GetField("LimitAmountOfBundleMembers"); limit.Kind == storage.ValueInteger && limit.Integer >= 1000 {
		const message = "Limit Amount of Bundle Members: value outside of valid range on numeric field: "
		number := strconv.FormatInt(limit.Integer, 10)
		if apexversion.AtLeast(e.Options.ApexSourceAPIVersion, 65) {
			number = "the number " + number + " is too large; please enter a value with no more than 3 digits and 0 decimal places"
		}
		return dmlErrorf("NUMBER_OUTSIDE_VALID_RANGE", []string{"LimitAmountOfBundleMembers"}, "%s", message+number)
	}
	for _, rule := range []struct {
		field   string
		minimum int64
		message string
	}{
		{"LimitAmountOfBundleMembers", 2, "value outside of valid range on numeric field: "},
		{"LimitDurationOfBundle", 0, "The value must be greater than or equal to zero."},
		{"ConstantTimeValue", 0, "The value must be greater than or equal to zero."},
		{"Priority", 1, "The value must be greater than zero."},
	} {
		value, _ := record.GetField(rule.field)
		if value.Kind != storage.ValueInteger || value.Integer >= rule.minimum {
			continue
		}
		message := rule.message
		if rule.field == "LimitAmountOfBundleMembers" {
			message += strconv.FormatInt(value.Integer, 10)
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{rule.field}, "%s", message)
	}
	return nil
}

// bundleStatement is what the stored bundle configs and policies looked like
// when a DML statement began.
type bundleStatement struct {
	configStored bool
	configs      int
	// policies are the stored policies; final has the ones the statement
	// changes, as they will be after it.
	policies map[storage.ID]bool
	final    map[storage.ID]storage.Record
	// relied has the changed policies whose new values decided about another
	// row; reached the ones whose own turn to save has come, so that what is
	// stored for them is final.
	relied, reached map[storage.ID]bool
	// lost has the changed policies refused for a unique value; kept the ones
	// among them that keep their stored values, with that refusal.
	lost, kept map[storage.ID]error
}

// beginBundleStatement notes the bundle objects before a statement changes
// them. The org has one bundle config, but rows of one statement do not see
// each other. Policies may exchange unique values within one statement.
func (e *Engine) beginBundleStatement(records []storage.Record) func() {
	configs, policies := 0, false
	for _, record := range records {
		if strings.EqualFold(record.Object, string(bundleConfigObject)) {
			configs++
		}
		policies = policies || strings.EqualFold(record.Object, string(bundlePolicyObject))
	}
	previous := e.bundle
	e.bundle = bundleStatement{configs: configs}
	if configs > 0 {
		for _, stored := range e.Org.Objects[string(bundleConfigObject)].Records {
			if !stored.System.IsDeleted {
				e.bundle.configStored = true
				break
			}
		}
	}
	if policies {
		object := e.Org.Objects[string(bundlePolicyObject)]
		stored := object.Records
		fields := e.bundlePolicyUniqueFields(object.Definition)
		e.bundle.relied, e.bundle.reached = make(map[storage.ID]bool), make(map[storage.ID]bool)
		e.bundle.lost, e.bundle.kept = make(map[storage.ID]error), make(map[storage.ID]error)
		e.bundle.policies = make(map[storage.ID]bool, len(stored))
		for id := range stored {
			e.bundle.policies[id] = true
		}
		e.bundle.final = make(map[storage.ID]storage.Record)
		for _, record := range records {
			if !strings.EqualFold(record.Object, string(bundlePolicyObject)) {
				continue
			}
			if id, existing, found := storage.LookupRecordByID(stored, record.ID); found {
				final := storage.Record{Fields: map[string]storage.Value{}}
				for _, field := range fields {
					if value, ok := batchFinalUniqueValue(record, existing, field); ok {
						final.Fields[field] = value
					}
				}
				NormalizeTextWrites(object.Definition, e.Org.Namespace, &final, "")
				e.bundle.final[id] = final
			}
		}
	}
	return func() { e.bundle = previous }
}

// saveBundleRows runs save, which fills results. Policies may exchange unique
// values within a statement, but a row that fails keeps its own: the statement
// is then saved again with its stored values, until no other row relies on it.
// Rows that fail another check go first, since they take no value from anyone;
// then the lowest id that lost a value, whose loss no other row can undo.
//
// NATIVE internal/apextest/testdata/conformance/recordset_filter_criteria/org.tsv L2Bs.allRows
func (e *Engine) saveBundleRows(records []storage.Record, results []Result, save func()) {
	exchange := len(e.bundle.final) > 1
	for {
		point := e.beginRollbackPoint(exchange)
		save()
		again := false
		var loser storage.ID
		for i, result := range results {
			if result.Success || !exchange {
				continue
			}
			for id := range e.bundle.relied {
				if !storage.IDsEqual(id, records[i].ID) {
					continue
				}
				if e.bundle.lost[id] == nil {
					delete(e.bundle.final, id)
					again = true
				} else if loser == "" || id.String() < loser.String() {
					loser = id
				}
			}
		}
		if !again && loser != "" {
			e.bundle.kept[loser] = e.bundle.lost[loser]
			delete(e.bundle.final, loser)
			again = true
		}
		if !again {
			point.Keep()
			return
		}
		if err := e.restoreRollbackPoint(point); err != nil {
			for i, record := range records {
				results[i] = resultFromError(record.ID, err)
			}
			return
		}
		clear(e.bundle.relied)
		clear(e.bundle.reached)
		clear(e.bundle.lost)
	}
}

// bundlePolicyUniqueFields lists the unique fields of a bundle policy. Its name
// and its priority are both unique; a custom field may be.
func (e *Engine) bundlePolicyUniqueFields(definition storage.ObjectDefinition) []string {
	fields := []string{"Name", "Priority"}
	for _, field := range e.uniqueFieldNames(string(bundlePolicyObject), definition) {
		if !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	return fields
}

func sameUniqueValue(field storage.Field, left, right storage.Record, name string) bool {
	a, _ := left.GetField(name)
	b, _ := right.GetField(name)
	if a.Kind == storage.ValueString && a.String == "" {
		return false
	}
	keys := uniqueValueKeys(field, b)
	return slices.ContainsFunc(uniqueValueKeys(field, a), func(key string) bool { return slices.Contains(keys, key) })
}

// validateBundlePolicyUnique reports every standard value a bundle policy
// shares with a stored one. A shared custom value is reported alone, and a test
// names neither its field nor the record; a partial save does the same for
// two shared values when one is that of another row it saves.
func (e *Engine) validateBundlePolicyUnique(record storage.Record, currentID storage.ID) error {
	if materializedDMLObject(record.Object) != bundlePolicyObject {
		return nil
	}
	if err := e.bundle.kept[currentID]; err != nil {
		return err
	}
	err := e.sharedBundlePolicyValues(record, currentID)
	if _, changes := e.bundle.final[currentID]; changes && err != nil {
		e.bundle.lost[currentID] = err
	}
	return err
}

func (e *Engine) sharedBundlePolicyValues(record storage.Record, currentID storage.ID) error {
	const unnamed = "duplicate value found: <unknown> duplicates value on record with id: <unknown>"
	if _, changes := e.bundle.final[currentID]; changes {
		e.bundle.reached[currentID] = true
	}
	object := e.Org.Objects[record.Object]
	var shared []string
	fresh := false
	for _, name := range e.bundlePolicyUniqueFields(object.Definition) {
		field := object.Definition.Fields[name]
		var first storage.ID
		for id, stored := range object.Records {
			if stored.System.IsDeleted || id == currentID {
				continue
			}
			same := sameUniqueValue(field, record, stored, name)
			if final, changes := e.bundle.final[id]; changes && !e.bundle.reached[id] {
				// Of two changed rows that end on one value the lower id gets it,
				// wherever it is in the list (L2Bv.edgeText).
				takes := sameUniqueValue(field, record, final, name)
				lost := takes && id.String() < currentID.String()
				if same && !takes || lost {
					e.bundle.relied[id] = true
				}
				same = same && takes || lost
			}
			if !same {
				continue
			}
			_, changed := e.bundle.final[id]
			fresh = fresh || changed || e.bundle.policies != nil && !e.bundle.policies[id]
			if first == "" || id.String() < first.String() {
				first = id
			}
		}
		if first == "" {
			continue
		}
		duplicate := fmt.Sprintf("%s duplicates value on record with id: %s", name, first)
		if hasSuffixFold(name, "__c") {
			if e.flowFaultInTest() {
				return dmlErrorf("DUPLICATE_VALUE", nil, unnamed)
			}
			return dmlErrorf("DUPLICATE_VALUE", nil, "duplicate value found: %s", duplicate)
		}
		shared = append(shared, duplicate)
	}
	if len(shared) == 0 {
		return nil
	}
	if fresh && e.Options.PartialSave && len(shared) > 1 {
		return dmlErrorf("DUPLICATE_VALUE", nil, unnamed)
	}
	return dmlErrorf("DUPLICATE_VALUE", nil, "duplicate value found: %s", strings.Join(shared, ", "))
}

// validateAutomationUnique checks a record that a workflow or flow changed. Its
// values are not those of the statement that started the automation.
func (e *Engine) validateAutomationUnique(objectName string, definition storage.ObjectDefinition, record storage.Record) error {
	if err := e.validateUnique(objectName, definition, record, record.ID); err != nil {
		return err
	}
	previous := e.bundle
	e.bundle = bundleStatement{}
	defer func() { e.bundle = previous }()
	return e.validateBundlePolicyUnique(record, record.ID)
}

// validateBundleUndelete refuses to restore a bundle config beside another, or
// a policy with a unique value that is taken.
func (e *Engine) validateBundleUndelete(record storage.Record, id storage.ID) error {
	if materializedDMLObject(record.Object) == bundleConfigObject && (e.bundle.configStored || e.bundle.configs > 1) {
		return dmlErrorf("UNDELETE_FAILED", nil, "We couldn’t restore this appointment bundle config because you can’t have more than one.")
	}
	return e.validateBundlePolicyUnique(record, id)
}

func (e *Engine) validateSingleBundleConfig(record storage.Record) error {
	if materializedDMLObject(record.Object) == bundleConfigObject && e.bundle.configStored {
		return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", []string{"Id"}, "We couldn’t create this appointment bundle config because you can’t have more than one.")
	}
	return nil
}
