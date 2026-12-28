package apextest

import (
	"strings"
	"testing"
)

// NATIVE merge_refusal_stages/org.tsv:18-113. The loser is deleted
// before the master update. Either after trigger can veto the entire merge.
func TestSaveAttemptMergeStages(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"classes/Sr.cls"] = strings.Replace(files[summaryRoot+"classes/Sr.cls"], "public class Sr {", "public class Sr { public static String log='',stage='';", 1)
	summaryTrigger(files, "MergeAccounts", `Account (before delete, after delete, before update, after update) {
    if(Sr.active){
        String stage=(Trigger.isBefore?'B':'A')+(Trigger.isDelete?'D':'U');
        Sr.log+=stage;
        if(stage=='AD') System.assertNotEquals(null,Trigger.old[0].MasterRecordId);
        if(stage==Sr.stage){
            insert new Task(Subject='temporary',Priority='Normal',Status='Not Started');
            if(Trigger.isDelete) Trigger.old[0].addError('refused');
            else Trigger.new[0].addError('refused');
        }
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(String stage,String expected,Boolean atomic) {
        Account a=new Account(Name='master'),b=new Account(Name='duplicate');insert new Account[]{a,b};
        Contact child=new Contact(LastName='child',AccountId=b.Id);insert child;
        Sr.active=true;Sr.stage=stage;a.Name='edited';
        try {
            Database.MergeResult res=Database.merge(a,b,atomic);
            System.assert(!atomic && !res.isSuccess());
            System.assertEquals('refused',res.getErrors()[0].getMessage());
        } catch (DmlException e) {System.assert(atomic); System.assertEquals(0,e.getDmlIndex(0));}
        Sr.active=false;
        System.assertEquals(expected,Sr.log);
        System.assertEquals('edited',a.Name);
        System.assertEquals('master',[SELECT Name FROM Account WHERE Id=:a.Id].Name);
        System.assertEquals('duplicate',[SELECT Name FROM Account WHERE Id=:b.Id].Name);
        System.assertEquals(b.Id,[SELECT AccountId FROM Contact WHERE Id=:child.Id].AccountId);
        System.assertEquals(0,[SELECT COUNT() FROM Task WHERE Subject='temporary']);
        a.Name='next';update a;
        System.assertEquals('next',[SELECT Name FROM Account WHERE Id=:a.Id].Name);
    }
    @IsTest static void afterDelete(){check('AD','BDAD',false);}
    @IsTest static void afterUpdate(){check('AU','BDADBUAU',false);}
    @IsTest static void atomicDelete(){check('AD','BDAD',true);}
    @IsTest static void atomicUpdate(){check('AU','BDADBUAU',true);}
    @IsTest static void beforeUpdate(){check('BU','BDADBU',false);}
}`
	checkSummaryCases(t, files, 5)
}
