package sema

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestResultSnapshotCoversCompleteResultShape(t *testing.T) {
	fields := reflect.VisibleFields(reflect.TypeOf(Result{}))
	gotNames := make([]string, 0, len(fields))
	for _, field := range fields {
		gotNames = append(gotNames, field.Name)
	}
	wantNames := []string{"Project", "Summary", "Diagnostics", "Types", "ReceiverTriviaDiagnostic"}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("Result fields changed; update ResultSnapshot to preserve every field\nwant: %v\n got: %v", wantNames, gotNames)
	}
}

func TestResultSnapshotDeepCopyClassifiesReferenceFields(t *testing.T) {
	assertReferenceFields := func(name string, value any, allowed map[string]reflect.Kind) {
		t.Helper()
		for _, field := range reflect.VisibleFields(reflect.TypeOf(value)) {
			switch field.Type.Kind() {
			case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
				if allowed[field.Name] != field.Type.Kind() {
					t.Errorf("%s.%s has reference kind %s; update cloneResult before accepting it", name, field.Name, field.Type.Kind())
				}
			}
		}
	}
	assertReferenceFields("Result", Result{}, map[string]reflect.Kind{
		"Diagnostics": reflect.Slice,
		"Types":       reflect.Map,
	})
	assertReferenceFields("Diagnostic", diagnostic.Diagnostic{}, map[string]reflect.Kind{
		"Range":          reflect.Pointer,
		"SavedCallRange": reflect.Pointer,
		"NativeLine":     reflect.Pointer,
		"NativePosition": reflect.Pointer,
		"RecoveryAnchor": reflect.Pointer,
	})
	assertReferenceFields("ProjectInfo", typesys.ProjectInfo{}, nil)
	assertReferenceFields("Summary", Summary{}, nil)
	assertReferenceFields("TypeReference", TypeReference{}, nil)

	// C043 has a native line of -1. Both incoming and returned diagnostics
	// remain request-local, including a NativeLine without a Range.
	line := -1
	input := Result{Diagnostics: []diagnostic.Diagnostic{{NativeLine: &line}}}
	snapshot := SnapshotResult(input)
	line = 99
	first := snapshot.Result()
	if first.Diagnostics[0].NativeLine == nil || *first.Diagnostics[0].NativeLine != -1 {
		t.Fatal("input mutation reached diagnostic snapshot")
	}
	*first.Diagnostics[0].NativeLine = 42
	second := snapshot.Result()
	if second.Diagnostics[0].NativeLine == nil || *second.Diagnostics[0].NativeLine != -1 {
		t.Fatal("returned mutation reached diagnostic snapshot")
	}
	withoutNativeCoordinates := EstimateResultRetainedBytes(Result{Diagnostics: []diagnostic.Diagnostic{{}}})
	if EstimateResultRetainedBytes(second) <= withoutNativeCoordinates {
		t.Fatal("native-line allocation omitted from retained-byte estimate")
	}

	wantPosition := diagnostic.Position{Line: 6, Column: 14, Offset: 43}
	position := wantPosition
	snapshot = SnapshotResult(Result{Diagnostics: []diagnostic.Diagnostic{{NativePosition: &position}}})
	position = diagnostic.Position{Line: 99}
	first = snapshot.Result()
	if got := first.Diagnostics[0].NativePosition; got == nil || *got != wantPosition {
		t.Fatalf("native position after input mutation = %v, want %v", got, wantPosition)
	}
	*first.Diagnostics[0].NativePosition = diagnostic.Position{Column: 42}
	second = snapshot.Result()
	if got := second.Diagnostics[0].NativePosition; got == nil || *got != wantPosition {
		t.Fatalf("native position after result mutation = %v, want %v", got, wantPosition)
	}
	withoutAnchor := EstimateResultRetainedBytes(second)
	if withoutAnchor <= withoutNativeCoordinates {
		t.Fatal("native-position allocation omitted from retained-byte estimate")
	}

	anchor := diagnostic.Position{Line: 3, Column: 1}
	wantAnchor := anchor
	input = second
	input.Diagnostics[0].RecoveryAnchor = &anchor
	snapshot = SnapshotResult(input)
	anchor.Column = 2
	first = snapshot.Result()
	if got := first.Diagnostics[0].RecoveryAnchor; got == nil || *got != wantAnchor {
		t.Fatalf("recovery anchor after input mutation = %v, want %v", got, wantAnchor)
	}
	first.Diagnostics[0].RecoveryAnchor.Column = 3
	second = snapshot.Result()
	if got := second.Diagnostics[0].RecoveryAnchor; got == nil || *got != wantAnchor {
		t.Fatalf("recovery anchor after result mutation = %v, want %v", got, wantAnchor)
	}
	if EstimateResultRetainedBytes(second) <= withoutAnchor {
		t.Fatal("recovery-anchor allocation omitted from retained-byte estimate")
	}
	saved := diagnostic.Range{Start: diagnostic.Position{Line: 1, Column: 62}}
	input = Result{Diagnostics: []diagnostic.Diagnostic{{SavedCallRange: &saved}}}
	snapshot = SnapshotResult(input)
	incremental := cloneDiagnostics(input.Diagnostics)
	saved.Start.Column++
	snapshot.Result().Diagnostics[0].SavedCallRange.Start.Column++
	if snapshot.Result().Diagnostics[0].SavedCallRange.Start.Column != 62 || incremental[0].SavedCallRange.Start.Column != 62 {
		t.Fatal("saved call range changed after mutating a diagnostic copy")
	}
	if EstimateResultRetainedBytes(input) <= withoutNativeCoordinates {
		t.Fatal("saved call range allocation omitted from retained-byte estimate")
	}
}

func TestEstimateResultRetainedBytesCountsContainersAndRanges(t *testing.T) {
	small := EstimateResultRetainedBytes(Result{})
	large := EstimateResultRetainedBytes(Result{
		Diagnostics: []diagnostic.Diagnostic{{Range: &diagnostic.Range{}}},
		Types:       map[string]TypeReference{"Account": {Name: "Account", Kind: TypeSchema}},
	})
	if small <= 0 || large <= small {
		t.Fatalf("retained estimates small=%d large=%d", small, large)
	}
}

func TestResultSnapshotPreservesReceiverTriviaDiagnostic(t *testing.T) {
	for _, flag := range []bool{false, true} {
		snapshot := SnapshotResult(Result{ReceiverTriviaDiagnostic: flag})
		if got := snapshot.Result().ReceiverTriviaDiagnostic; got != flag {
			t.Fatalf("snapshot flag = %t, want %t", got, flag)
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		var restored ResultSnapshot
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		if got := restored.Result().ReceiverTriviaDiagnostic; got != flag {
			t.Fatalf("round-trip flag = %t, want %t", got, flag)
		}
	}
}

func TestResultSnapshotPreservesIncompatibleMethodOwner(t *testing.T) {
	want := diagnostic.Diagnostic{Code: "GLADESEMA009", IncompatibleMethodOwner: "Dependency"}
	publicJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var publicFields map[string]json.RawMessage
	if err := json.Unmarshal(publicJSON, &publicFields); err != nil {
		t.Fatal(err)
	}
	if _, present := publicFields["incompatibleMethodOwner"]; present {
		t.Errorf("public diagnostic JSON includes incompatibleMethodOwner: %s", publicJSON)
	}

	data, err := json.Marshal(SnapshotResult(Result{Diagnostics: []diagnostic.Diagnostic{want}}))
	if err != nil {
		t.Fatal(err)
	}
	var restored ResultSnapshot
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if got := restored.Result().Diagnostics; !reflect.DeepEqual(got, []diagnostic.Diagnostic{want}) {
		t.Fatalf("cached overload diagnostic = %+v, want %+v", got, want)
	}
}

func TestResultSnapshotPreservesNativeDiagnosticFlags(t *testing.T) {
	// Historical query fields use the captured saved-source diagnostic.
	// Anonymous declaration diagnostics use absolute request line numbers.
	line := 1
	want := []diagnostic.Diagnostic{
		{Code: "GLADESEMA_QUERY_FIELD", HistoricalQueryField: true},
		{Code: "GLADESEMA009", SavedCallRange: &diagnostic.Range{Start: diagnostic.Position{Line: 1, Column: 62}}},
		{Code: "GLADESEMA032", NativeLine: &line, NativeLineAbsolute: true},
		{Code: "GLADESEMA002", NativeRow: true},
		{Code: "GLADESEMA004", NativeRow: true, UndeclaredPackage: true},
		{Code: "GLADESEMA013", RecoveryAnchor: &diagnostic.Position{Line: 3, Column: 1, Offset: 70}},
	}
	data, err := json.Marshal(SnapshotResult(Result{Diagnostics: want}))
	if err != nil {
		t.Fatal(err)
	}
	var restored ResultSnapshot
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if got := restored.Result().Diagnostics; !reflect.DeepEqual(got, want) {
		t.Errorf("cached native diagnostic flags were lost: got %+v, want %+v", got, want)
	}
}
