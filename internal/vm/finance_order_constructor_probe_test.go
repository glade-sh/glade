package vm

import (
	"fmt"
	"testing"
)

func TestFinanceOrderConstructorProbe(t *testing.T) {
	for api := 50; api <= 68; api++ {
		if api == 62 || api == 67 {
			continue
		}
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			runFinanceOrderProbe(t, api, `
Decimal total = (Decimal)Order.SObjectType.newSObject(null, true).get('TotalAmount');
System.assertEquals('0.00', JSON.serialize(total));
System.assertEquals(2, total.scale());
Schema.SObjectType finance = Schema.getGlobalDescribe().get('FinanceTransaction');
System.assertEquals('External', finance.newSObject(null, true).get('CreationMode'));
`)
		})
	}
}
