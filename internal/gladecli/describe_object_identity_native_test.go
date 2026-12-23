package gladecli

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// NATIVE describe result heap ../apextest/testdata/conformance/describe_object_identity/org.tsv:2 anonymous 50.0
// Every object of the native global describe costs its captured heap and has
// the captured texts.
func TestDescribeObjectIdentityNativeConformance(t *testing.T) {
	implementing := map[string]int{"alternativepaymentmethod": 13, "cardpaymentmethod": 13, "digitalwallet": 13}
	want := map[string][]string{}
	for _, row := range readSemaNativeTSV(t, "../apextest/testdata/conformance/describe_object_identity", "org.tsv")[1:] {
		api, object := row[0], row[2]
		growth, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		// The first object of each run of 200 pays for the list storage.
		if len(want[api])%200 == 0 {
			growth -= 8
		}
		if length, err := strconv.Atoi(row[4]); err != nil {
			t.Fatal(err)
		} else if object != "paymentmethod" && growth != 36+length+implementing[object] {
			t.Errorf("%s %s: native growth %d with %d bytes of text", api, object, growth, length)
		}
		want[api] = append(want[api], object+"~"+strconv.Itoa(growth)+"~"+row[4])
	}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		if len(want[api]) < 900 {
			t.Fatalf("API %s: %d rows", api, len(want[api]))
		}
		t.Run(api, func(t *testing.T) {
			// PaymentMethod also keeps getImplementedBy, which Glade leaves null.
			body := fmt.Sprintf(`
Map<String, Schema.SObjectType> available = Schema.getGlobalDescribe();
List<Schema.DescribeSObjectResult> held = new List<Schema.DescribeSObjectResult>();
held.add(Account.SObjectType.getDescribe());
List<String> wrong = new List<String>();
Integer before = 0;
Integer after = 0;
for (String row : '%s'.split(';')) {
    List<String> cells = row.split('~');
    Schema.SObjectType token = available.get(cells[0]);
    if (cells[0] == 'paymentmethod') { continue; }
    before = Limits.getHeapSize();
    held.add(token.getDescribe());
    after = Limits.getHeapSize();
    Schema.DescribeSObjectResult result = token.getDescribe();
    Integer length = 0;
    for (String text : new List<String>{ result.getLabel(), result.getLabelPlural(), result.getKeyPrefix(), result.getAssociateEntityType(), result.getAssociateParentEntity() }) {
        length += text == null ? 0 : text.length();
    }
    if (after - before != Integer.valueOf(cells[1]) || length != Integer.valueOf(cells[2])) {
        wrong.add(row + ' Glade ' + (after - before) + ' ' + length + ' ' + result.getLabel() + '/' + result.getLabelPlural() + '/' + result.getKeyPrefix());
    }
}
System.assertEquals(0, wrong.size(), String.join(wrong, '; '));`, strings.Join(want[api], ";"))
			runPlainDescribeSources(t, api, "anonymous", `{"edition":"Developer","features":[],"settings":{}}`, body, "@IsTest private class Probe62 { @IsTest static void runProbe() {"+body+"} }")
		})
	}
}
