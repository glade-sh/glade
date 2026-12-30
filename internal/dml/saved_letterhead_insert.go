package dml

import (
	"fmt"
	"math/rand/v2"

	"github.com/glade-sh/glade/internal/storage"
)

const enhancedLetterheadObject materializedDMLObject = "EnhancedLetterhead"

// PlatformFaultMessageOnly reports a platform fault whose test result
// carries the message without an exception type.
func (r Result) PlatformFaultMessageOnly() bool { return r.platformFaultMessageOnly }

// PlatformFaultType names the Apex exception type of a platform fault. It is
// empty when the fault keeps the default runtime type.
func (r Result) PlatformFaultType() string { return r.platformFaultType }

// SavedLetterheadFault names the saved letterhead fault a row raised.
type SavedLetterheadFault uint8

const (
	// NoSavedLetterheadFault marks any other row result.
	NoSavedLetterheadFault SavedLetterheadFault = iota
	// SavedLetterheadClearedFault marks a row that clear() emptied.
	SavedLetterheadClearedFault
	// SavedLetterheadCopyFault marks a shallow or deep SObject.clone copy of
	// a row that clear() emptied.
	SavedLetterheadCopyFault
)

// SavedLetterheadFault reports which saved letterhead fault the row raised.
func (r Result) SavedLetterheadFault() SavedLetterheadFault { return r.savedLetterheadFault }

// FlowSystemFault reports the internal error of a flow that the save started.
func (r Result) FlowSystemFault() bool {
	return r.PlatformFault && r.platformFaultType != "" && r.savedLetterheadFault == 0
}

// StatementPlatformFault picks the row whose platform fault ends a list
// insert statement. The first faulting row wins, except that on the saved
// letterhead route the first copy of a cleared row outranks a cleared row
// listed before it, in either order
// (letterhead_statement_copies/org.tsv:5-7, letterhead_deep_statement/org.tsv:2-4).
func StatementPlatformFault(results []Result) (Result, bool) {
	first := -1
	for i, row := range results {
		if !row.PlatformFault {
			continue
		}
		if first < 0 {
			first = i
			if row.savedLetterheadFault != SavedLetterheadClearedFault {
				break
			}
			continue
		}
		if row.savedLetterheadFault == SavedLetterheadCopyFault {
			return row, true
		}
	}
	if first < 0 {
		return Result{}, false
	}
	return results[first], true
}

// Error codes of the letterhead faults on each captured insert route.
const (
	savedLetterheadFaultScalarCode = 1133912313  // cleared row, partial Database.insert(record, false)
	savedLetterheadFaultListCode   = 1709832719  // cleared row, default-mode list insert statement
	savedLetterheadClearedCopyCode = -1187295299 // shallow clone of a cleared row, both routes
	savedLetterheadDeepCloneCode   = -1845616714 // deep SObject.clone of a cleared row, both routes
)

// validateSavedLetterheadInsert checks a saved-test letterhead built with
// newSObject(null, true) that has a Name but no header or footer. Such a row
// fails with FIELD_INTEGRITY_EXCEPTION. A row that clear() emptied, with no
// deep copy in its clone chain, raises an Internal Salesforce Error instead;
// its error code depends on the insert route. A shallow clone of such a row
// raises a System.UnexpectedException on both routes, and so does its deep
// SObject.clone with another code. On the list statement a copy's fault
// outranks a cleared row's (StatementPlatformFault). List.deepClone of a
// cleared row fails in the VM before any insert. Inside a System.runAs block
// of the running user only the cleared row is checked.
func (e *Engine) validateSavedLetterheadInsert(record storage.Record) error {
	origin := record.SavedLoadedConstructor()
	if materializedDMLObject(record.Object) != enhancedLetterheadObject || origin == storage.SavedLoadedNone ||
		missingInsertField(record, "Name") || !missingInsertField(record, "LetterheadHeader") || !missingInsertField(record, "LetterheadFooter") {
		return nil
	}
	if e.Options.SavedLetterheadRunAs && origin != storage.SavedLoadedCleared {
		return nil
	}
	list := e.Options.SavedLetterheadListStatement
	switch origin {
	case storage.SavedLoadedCleared:
		code := savedLetterheadFaultScalarCode
		if list {
			code = savedLetterheadFaultListCode
		}
		message := fmt.Sprintf("Internal Salesforce Error: %d-%d (%d) (%d)", rand.Int32(), 1+rand.Int32N(9_999_999), code, code)
		return dmlError{code: "UNKNOWN_EXCEPTION", message: message, platformFault: true, platformFaultMessageOnly: true,
			savedLetterheadFault: SavedLetterheadClearedFault}
	case storage.SavedLoadedClearedCopy:
		return savedLetterheadSystemError(savedLetterheadClearedCopyCode)
	case storage.SavedLoadedClearedDeepClone:
		return savedLetterheadSystemError(savedLetterheadDeepCloneCode)
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "FIELD_INTEGRITY_EXCEPTION")
}

func savedLetterheadSystemError(code int) error {
	message := fmt.Sprintf("Salesforce System Error: %d-%d (%d) (%d)", rand.Int32(), 1+rand.Int32N(9_999_999), code, code)
	return dmlError{code: "UNKNOWN_EXCEPTION", message: message, platformFault: true, platformFaultType: "System.UnexpectedException",
		savedLetterheadFault: SavedLetterheadCopyFault}
}
