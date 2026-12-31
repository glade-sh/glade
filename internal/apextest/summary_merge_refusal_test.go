package apextest

import (
	"strings"
	"testing"
)

// NATIVE merge_refusal_stages/org.tsv:18-113. The loser is deleted
// before the master update. Either after trigger can veto the entire merge. A
// refused delete reports DELETE_FAILED, a refused update its own code.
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
        StatusCode code=stage.endsWith('D')?StatusCode.DELETE_FAILED:StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION;
        try {
            Database.MergeResult res=Database.merge(a,b,atomic);
            System.assert(!atomic && !res.isSuccess());
            System.assertEquals('refused',res.getErrors()[0].getMessage());
            System.assertEquals(code,res.getErrors()[0].getStatusCode());
            System.assertEquals(0,res.getErrors()[0].getFields().size());
        } catch (DmlException e) {
            System.assert(atomic); System.assertEquals(0,e.getDmlIndex(0));
            System.assertEquals(code,e.getDmlType(0)); System.assertEquals('refused',e.getDmlMessage(0));
        }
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
    @IsTest static void beforeDelete(){check('BD','BD',false);}
    @IsTest static void atomicBeforeDelete(){check('BD','BD',true);}
}`
	checkSummaryCases(t, files, 7)
}

// The refused loser gives the merge its error, whatever its position. The rows
// of merge_refusal_stages/org.tsv refuse the first. Apex saved before API 50
// keeps the answer of v0.5.4: its own status code, and no error if only the second
// record is refused.
func TestMergeReportsTheRefusedLoser(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"classes/Sr.cls"] = strings.Replace(files[summaryRoot+"classes/Sr.cls"], "public class Sr {", "public class Sr { public static String stage='';", 1)
	summaryTrigger(files, "MergeAccounts", `Account (before delete, after delete) {
    if(Sr.active && Sr.stage==(Trigger.isBefore?'B':'A')) for(Account a:Trigger.old) if(a.Name.startsWith('bad')) a.addError('refused '+a.Name);
}`)
	test := func(name, code, second string) string {
		return `@IsTest private class ` + name + ` {
    static void check(String stage,String first,String second,String expected) {
        Account a=new Account(Name='master'),b=new Account(Name=first),c=new Account(Name=second);insert new Account[]{a,b,c};
        Sr.active=true;Sr.stage=stage;
        for(Boolean atomic:new Boolean[]{false,true}) try {
            Database.MergeResult[] res=Database.merge(a,new List<Account>{b,c},atomic);
            System.assert(!atomic); System.assertEquals(1,res.size()); System.assert(!res[0].isSuccess());
            if(second.startsWith('bad') && !first.startsWith('bad') && ` + second + `) { System.assertEquals(null,res[0].getErrors()); continue; }
            System.assertNotEquals(null,res[0].getErrors());
            System.assertEquals('` + code + ` refused '+expected,res[0].getErrors()[0].getStatusCode().name()+' '+res[0].getErrors()[0].getMessage());
        } catch (DmlException e) {
            System.assert(atomic,e.getMessage()); System.assertEquals('` + code + ` refused '+expected,e.getDmlType(0).name()+' '+e.getDmlMessage(0));
            if(!` + second + `) System.assertEquals('1 0',e.getNumDml()+' '+e.getDmlIndex(0));
        }
        Sr.active=false;
        System.assertEquals(3,[SELECT COUNT() FROM Account WHERE Name IN ('master',:first,:second)]);
    }
    @IsTest static void beforeFirst(){check('B','bad1','good','bad1');}
    @IsTest static void beforeSecond(){check('B','good','bad2','bad2');}
    @IsTest static void beforeBoth(){check('B','bad1','bad2','bad1');}
    @IsTest static void afterFirst(){check('A','bad1','good','bad1');}
    @IsTest static void afterSecond(){check('A','good','bad2','bad2');}
    @IsTest static void afterBoth(){check('A','bad1','bad2','bad1');}
}`
	}
	saveRepairSource(files, "classes/SrTest.cls", "ApexClass", test("SrTest", "DELETE_FAILED", "false"))
	saveRepairSource(files, "classes/SrOldTest.cls", "ApexClass", test("SrOldTest", "FIELD_CUSTOM_VALIDATION_EXCEPTION", "true"))
	meta := summaryRoot + "classes/SrOldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 12)
}
