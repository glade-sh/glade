package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Salesforce rejects a formula that calls a function with the wrong number of
// arguments ("Incorrect number of parameters for function"), so the local
// evaluator must not produce a value for those formulas.
func TestFormulaFunctionsRejectWrongArgumentCounts(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "ArityProbe__c", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}
	record := storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{"Name": storage.StringValue("alpha beta")}}
	field := storage.Field{APIName: "Out__c", Type: storage.FieldCalculated, DisplayType: "STRING"}
	// name -> argument counts that Salesforce accepts; every other count is invalid.
	accepts := map[string][]int{
		"NOT": {1}, "ISNEW": {0}, "ISBLANK": {1}, "BLANKVALUE": {2}, "ISNULL": {1}, "NULLVALUE": {2},
		"CONTAINS": {2}, "BEGINS": {2}, "LEFT": {2}, "RIGHT": {2}, "MID": {3}, "SUBSTITUTE": {3},
		"BR": {0}, "REGEX": {2}, "INCLUDES": {2}, "ISPICKVAL": {2}, "TEXT": {1}, "UPPER": {1},
		"TODAY": {0}, "NOW": {0}, "MINUTE": {1}, "DATE": {3}, "DAY": {1}, "MONTH": {1}, "YEAR": {1},
		"FLOOR": {1}, "ROUND": {2}, "ABS": {1}, "MOD": {2}, "LEN": {1}, "CEILING": {1}, "SQRT": {1},
		"EXP": {1}, "LN": {1}, "LOG": {1}, "POWER": {2}, "VALUE": {1}, "ISNUMBER": {1}, "TRIM": {1},
		"ADDMONTHS": {2}, "WEEKDAY": {1}, "DATEVALUE": {1}, "DATETIMEVALUE": {1}, "TIMEVALUE": {1},
		"CASESAFEID": {1}, "FIND": {2, 3}, "LPAD": {2, 3}, "RPAD": {2, 3},
	}
	for name, valid := range accepts {
		for count := 0; count <= 4; count++ {
			if count == valid[0] || (len(valid) > 1 && count == valid[1]) {
				continue
			}
			args := make([]string, count)
			for i := range args {
				args[i] = "1"
			}
			formula := name + "(" + strings.Join(args, ",") + ")"
			if _, _, ok := EvaluateRecordFormulaValueInOrg(formula, field, nil, definition, record); ok {
				t.Errorf("%s evaluated although %d argument(s) is invalid", formula, count)
			}
		}
	}
}
