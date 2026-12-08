package apextest

import (
	"encoding/json"
	"testing"
)

func TestAddressLocationR3G5Probe16NativeConformance(t *testing.T) {
	const source = `SObject parcel = new Schema.Address(Id='130000000000001AAA', City='Alderfen', ParentId='001000000000001AAA');
	String parent = 'editable';
	try {
		parcel.putSObject('Parent', new Schema.Location(Name='Neighbor Alder'));
	} catch (Exception e) {
		parent = e.getTypeName() + ':' + e.getMessage();
	}
	return parent;`
	testAddressLocationR3G5Runtime(t, "16", source, func(t *testing.T, expected map[string]json.RawMessage) string {
		t.Helper()
		var parent string
		if err := json.Unmarshal(expected["parent"], &parent); err != nil {
			t.Fatal(err)
		}
		return parent
	})
}
