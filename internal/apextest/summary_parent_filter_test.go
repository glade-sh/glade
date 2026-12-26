package apextest

import "testing"

func TestSummaryFilteredParentDoesNotUpdateGrandparent(t *testing.T) {
	files := summaryRepairFiles()
	const base = "force-app/main/default/objects/"
	files[base+"SrtopP__c/fields/Include__c.field-meta.xml"] = `<CustomField><fullName>Include__c</fullName><label>Include</label><defaultValue>false</defaultValue><type>Checkbox</type></CustomField>`
	files[base+"SrtopG__c/fields/R__c.field-meta.xml"] = `<CustomField><fullName>R__c</fullName><label>Total</label>
        <summarizedField>SrtopP__c.R__c</summarizedField>
        <summaryFilterItems><field>SrtopP__c.Include__c</field><operation>equals</operation><value>true</value></summaryFilterItems>
        <summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type></CustomField>`
	classes := map[string]string{"Totals": `public class Totals {
        public static Decimal read() { return [SELECT R__c FROM SrtopG__c LIMIT 1].R__c; }
    }`}
	checkApexStatements(t, "62.0", classes, files, `
        SrtopG__c g = new SrtopG__c(Name='g');
        insert g;
        SrtopP__c excluded = new SrtopP__c(Name='p',P__c=g.Id,Include__c=false);
        SrtopP__c included = new SrtopP__c(Name='q',P__c=g.Id,Include__c=true);
        insert new List<SrtopP__c>{excluded,included};
        Sr.active = true;
        insert new SrtopC__c(Name='c',P__c=excluded.Id,Amount__c=5);
        System.assertEquals(0, Sr.runs);
        insert new SrtopC__c(Name='d',P__c=included.Id,Amount__c=2);
        System.assertEquals(1, Sr.runs);
        System.assertEquals(2, Totals.read());
    `)
}
