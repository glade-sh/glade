package apextest

import "testing"

func TestDescribeListWritesKeepOtherResults(t *testing.T) {
	values := ""
	for _, name := range []string{"A", "B", "C", "D", "E", "F", "G"} {
		values += "<value><fullName>" + name + "</fullName><default>false</default><label>" + name + "</label></value>"
	}
	files := map[string]string{
		"force-app/main/default/objects/Account/fields/Letter__c.field-meta.xml": `<CustomField><fullName>Letter__c</fullName><label>Letter</label><type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted>` + values + `</valueSetDefinition></valueSet></CustomField>`,
	}
	classes := map[string]string{"ByLetter": `public class ByLetter implements Comparator<Schema.PicklistEntry> {
        public Integer compare(Schema.PicklistEntry a, Schema.PicklistEntry b) {
            return b.getValue().compareTo(a.getValue());
        }
    }`}
	for name, write := range map[string]string{"sort": "a.sort(new ByLetter());", "index": "a[0] = a[6];", "set": "a.set(0, a[6]);", "remove": "a.remove(0); a.add(0, a[5]);"} {
		t.Run(name, func(t *testing.T) {
			checkApexStatements(t, "62.0", classes, files, `
                Schema.DescribeFieldResult d = Account.Letter__c.getDescribe();
                List<Schema.PicklistEntry> a = d.getPicklistValues();
                List<Schema.PicklistEntry> other = Account.Letter__c.getDescribe().getPicklistValues();
                System.assertEquals(7, a.size());
                `+write+`
                System.assertEquals('G', d.getPicklistValues()[0].getValue());
                String letters = '';
                for (Schema.PicklistEntry item : other) letters += item.getValue();
                System.assertEquals('ABCDEFG', letters);
            `)
		})
	}
}
