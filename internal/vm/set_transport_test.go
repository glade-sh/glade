package vm

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// The scan is the reference for mixed-type equality and insertion history.
// Compare the surviving values in order, including their original hashes.
func TestStringSetTransportMatchesScan(t *testing.T) {
	// Keep this test serial while it counts calls to the shared scan.
	scan := setTransportContains
	scans := 0
	setTransportContains = func(values []Value, hashes []setInsertionHash, item Value, hash setInsertionHash) bool {
		scans++
		return scan(values, hashes, item, hash)
	}
	defer func() { setTransportContains = scan }()
	machine := New(nil)
	for _, length := range []int{0, 31, 32, 96} {
		for _, variant := range []string{"plain", "tracked", "Id", "null", "error"} {
			t.Run(fmt.Sprintf("%s/%d", variant, length), func(t *testing.T) {
				// An empty set comes back as it is, so it starts with the empty slices.
				input := Set()
				input.setSetParts([]Value{}, []setInsertionHash{}, nil)
				for i := range length {
					item := String(fmt.Sprintf("Abc%d", i%27))
					if i%7 == 0 {
						item = String("abc0")
					}
					input.SetSet(append(input.Coll.GetSet(), item))
					input.setHashes(append(input.Coll.getHashes(), setInsertionHash{}))
				}
				if length > 0 {
					switch variant {
					case "tracked":
						input.Coll.GetSet()[length/2] = input.Coll.GetSet()[0]
						input.Coll.getHashes()[0] = setInsertionHash{key: "first", tracked: true}
						input.Coll.getHashes()[length/2] = setInsertionHash{key: "second", tracked: true}
					case "Id":
						input.Coll.GetSet()[length/2].Type = "Id"
					case "null":
						input.Coll.GetSet()[length/2] = Null
					}
				}
				failure := errors.New("coercion failed")
				calls := 0
				coerce := func(_ string, item Value) (Value, error) {
					calls++
					if variant == "error" && calls == length/2+1 {
						return Null, failure
					}
					return item, nil
				}
				got, err := coerceSetEntries(input, "String", coerce)
				if variant == "error" && length > 0 {
					if err != failure || got.Kind != ValueNull || calls != length/2+1 {
						t.Fatalf("error=%v, kind=%v, calls=%d", err, got.Kind, calls)
					}
					return
				}
				values := make([]Value, 0, length)
				hashes := make([]setInsertionHash, 0, length)
				for i, item := range input.Coll.GetSet() {
					hash := input.setInsertionHashAt(i)
					if !scan(values, hashes, item, hash) {
						values = append(values, item)
						hashes = append(hashes, hash)
					}
				}
				if err != nil || calls != length || !reflect.DeepEqual(got.Coll.GetSet(), values) || !reflect.DeepEqual(got.Coll.getHashes(), hashes) {
					t.Fatalf("transport differs from scan: error=%v calls=%d survivors=%d/%d", err, calls, len(got.Coll.GetSet()), len(values))
				}
				if variant == "plain" {
					wantScans := 0
					if length < 32 {
						wantScans = length
					}
					for _, assign := range []func(string, Value) (Value, error){coerceAssignable, machine.coerceAssignable} {
						scans = 0
						got, err := assign("Set<String>", input)
						if err != nil || !reflect.DeepEqual(got.Coll.GetSet(), values) || scans != wantScans {
							t.Fatalf("Set<String> assignment: error=%v, survivors=%d/%d, duplicate scans=%d, want %d", err, len(got.Coll.GetSet()), len(values), scans, wantScans)
						}
					}
				}
			})
		}
	}
}
