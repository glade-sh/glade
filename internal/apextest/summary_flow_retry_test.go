package apextest

import (
	"strings"
	"testing"
)

// NATIVE automation_and_chunk_replay/org.tsv:66-97. Each attempt reaches
// the log trigger. Only the last successful attempt leaves log records.
func TestSaveAttemptFlowSurvivors(t *testing.T) {
	files := summaryRepairFiles()
	summaryTrigger(files, "LogSave", `Account (before insert) {
    Sr.depth++;
    System.assertEquals(3, Trigger.size);
    for (Account a : Trigger.new) Sr.runs += Integer.valueOf(a.Name);
}`)
	files[summaryRoot+"flows/Srsum.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Write log</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><object>SrsumC__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(String stage, Boolean atomic) {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        List<SrsumC__c> rows = new List<SrsumC__c>();
        for (Integer i=0; i<5; i++) rows.add(new SrsumC__c(Name=String.valueOf(i),P__c=p.Id));
        insert rows;
        rows[1].Mode__c=stage; rows[3].Mode__c=stage;
        Sr.active=true;
        if (atomic) {
            try { update rows; System.assert(false); } catch (DmlException e) { System.assertEquals(2,e.getNumDml()); }
        } else {
            Database.SaveResult[] results=Database.update(rows,false);
            for (Integer i=0; i<5; i++) System.assertEquals(i!=1 && i!=3,results[i].isSuccess());
        }
        System.assertEquals(atomic ? 1 : 2, Sr.depth);
        System.assertEquals(atomic ? 6 : 12, Sr.runs);
        System.assertEquals(atomic ? 0 : 3, [SELECT COUNT() FROM Account]);
    }
    @IsTest static void early(){ check('before',false); }
    @IsTest static void validation(){ check('rule',false); }
    @IsTest static void late(){ check('bad',false); }
    @IsTest static void atomicEarly(){ check('before',true); }
    @IsTest static void atomicValidation(){ check('rule',true); }
    @IsTest static void atomicLate(){ check('bad',true); }
}`
	checkSummaryCases(t, files, 6)
}

// NATIVE automation_and_chunk_replay/org.tsv:2-65. Generic deletes
// split at 200. Typed deletes and restores use the entire collection.
func TestSaveAttemptDeleteBatchWidths(t *testing.T) {
	files := summaryRepairFiles()
	summaryTrigger(files, "Width", `Account (before delete, after delete, after undelete) {
    if (Trigger.isUndelete) Sr.depth=Trigger.size;
    else if (Trigger.isBefore) { Sr.runs++; Sr.depth+=Trigger.size; }
    else System.assertEquals(Trigger.size, Trigger.old.size());
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Integer width, Integer batches) {
        Account[] rows=new Account[]{};
        for (Integer i=0;i<width;i++) rows.add(new Account(Name='row'+i));
        insert rows;
        delete rows;
        System.assertEquals(1,Sr.runs);
        System.assertEquals(width,Sr.depth);
        Sr.depth=0;
        undelete rows;
        System.assertEquals(width,Sr.depth);
        List<SObject> generic=new List<SObject>();
        generic.addAll(rows);
        Sr.depth=0; Sr.runs=0;
        delete generic;
        System.assertEquals(batches,Sr.runs);
        System.assertEquals(width,Sr.depth);
        Sr.depth=0;
        undelete generic;
        System.assertEquals(width,Sr.depth);
    }
    // NATIVE dml_untyped_delete same and dml_row_order many.
    static List<SObject> reflected() {
        List<SObject> rows=(List<SObject>)Type.forName('List<Account>').newInstance();
        for(Integer i=0;i<201;i++) rows.add(new Account(Name='row'+i));
        insert rows;
        return rows;
    }
    @IsTest static void concreteView() {
        List<SObject> rows=reflected();
        delete rows;
        System.assertEquals(1,Sr.runs);
        System.assertEquals(201,Sr.depth);
    }
    @IsTest static void idList() {
        List<Id> ids=new List<Id>();
        for(SObject row:reflected()) ids.add(row.Id);
        Database.delete(ids);
        System.assertEquals(1,Sr.runs);
        System.assertEquals(201,Sr.depth);
    }
    @IsTest static void below(){ check(199,1); }
    @IsTest static void full(){ check(200,1); }
    @IsTest static void above(){ check(201,2); }
    @IsTest static void twice(){ check(401,3); }
}`
	checkSummaryCases(t, files, 6)
}

// NATIVE dml_row_order/org.tsv custom, forms, types. Flow creates
// follow the update trigger order within each run of one source type.
func TestSaveAttemptFlowCreateOrder(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"flows/LogNames.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Log names</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void save(Boolean mixed) {
        SrsumP__c[] p=new SrsumP__c[]{};
        for(Integer i=0;i<4;i++) p.add(new SrsumP__c(Name='row'+i));
        insert p;
        Contact c=new Contact(LastName='separate'); insert c;
        if(mixed) update new List<SObject>{p[3],p[1],c,p[2],p[0]};
        else {
            Database.SaveResult[] saved=Database.update(new SrsumP__c[]{p[3],p[1],p[2],p[0]},false);
            System.assertEquals(p[3].Id,saved[0].getId());
        }
        String names='';
        for(Account a:[SELECT Name FROM Account ORDER BY Id]) names+=a.Name;
        System.assertEquals(mixed?'row1row3row0row2':'row0row1row2row3',names);
    }
    @IsTest static void split(){save(true);}
    @IsTest static void together(){save(false);}
}`
	checkSummaryCases(t, files, 2)
}

// Keep the CreateAndUpdate order pinned by TestTriggerRowOrderFlowCreates
// when another Flow on the same source runs only on updates.
func TestSaveAttemptCombinedFlowOrder(t *testing.T) {
	files := summaryRepairFiles()
	for _, spec := range []struct{ action, object, field string }{
		{"CreateAndUpdate", "Contact", "LastName"},
		{"Update", "Account", "Name"},
	} {
		files[summaryRoot+"flows/Log"+spec.action+".flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Write names</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>` + spec.field + `</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>` + spec.object + `</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><object>SrsumP__c</object><recordTriggerType>` + spec.action + `</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	}
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void separateOrders() {
        SrsumP__c a=new SrsumP__c(Name='a'), b=new SrsumP__c(Name='b');
        insert new SrsumP__c[]{a,b};
        a.Name='new a'; b.Name='new b';
        update new SrsumP__c[]{b,a};
        String created='',updated='';
        for(Contact c:[SELECT LastName FROM Contact ORDER BY Id]) created+=c.LastName;
        for(Account x:[SELECT Name FROM Account ORDER BY Id]) updated+=x.Name;
        System.assertEquals('abnew bnew a',created);
        System.assertEquals('new anew b',updated);
    }
}`
	checkSummaryCases(t, files, 1)
}

// NATIVE line_access_and_chunk_failures/org.tsv:66-193,258-289.
// Failed chunks, retries and the following chunk each have their own view.
func TestSaveAttemptChunkVisibility(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"classes/Sr.cls"] = strings.Replace(files[summaryRoot+"classes/Sr.cls"], "public class Sr {", "public class Sr { public static String log='';", 1)
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update, after update) {
    Integer stored=[SELECT COUNT() FROM SrsumP__c WHERE Note__c='changed'];
    Sr.log+=(Trigger.isBefore?'B':'A')+Trigger.size+'@'+stored+' ';
    if (Trigger.isBefore==Sr.refuse) for (SrsumP__c p:Trigger.new) if(p.Name=='reject') p.addError('refused');
}`)
	summaryTrigger(files, "LogSave", `Account (before insert) { Sr.log+='F'+Trigger.size+' '; }`)
	files[summaryRoot+"flows/LogNames.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Log names</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void save(Integer width, Boolean atomic, Boolean generic, Boolean early, String expected) {
        SrsumP__c[] rows=new SrsumP__c[]{};
        Integer bad=width==199?198:199;
        for(Integer i=0;i<width;i++) rows.add(new SrsumP__c(Name=i==bad?'reject':'good'));
        insert rows;
        for(SrsumP__c row:rows) row.Note__c='changed';
        List<SObject> inputs=rows;
        if(generic) {inputs=new List<SObject>(); inputs.addAll(rows);}
        Sr.refuse=early;
        try {
            Database.SaveResult[] results=Database.update(inputs,atomic);
            System.assert(!atomic);
            for(Integer i=0;i<width;i++) System.assertEquals(i!=bad,results[i].isSuccess());
        } catch(DmlException e) {
            System.assert(atomic);
            System.assertEquals(bad,e.getDmlIndex(0));
        }
        System.assertEquals(expected,Sr.log.trim());
        System.assertEquals(atomic?0:width-1,[SELECT COUNT() FROM SrsumP__c WHERE Note__c='changed']);
        System.assertEquals(atomic?0:width-1,[SELECT COUNT() FROM Account]);
    }
    @IsTest static void below(){save(199,false,false,false,'B199@0 A199@199 F198 B198@0 A198@198 F198');}
    @IsTest static void full(){save(200,false,true,false,'B200@0 A200@200 F199 B199@0 A199@199 F199');}
    @IsTest static void beyond(){save(201,true,true,true,'B200@0 A199@199 F199 B1@0 A1@1 F1');}
    @IsTest static void early(){save(201,false,false,true,'B200@0 A199@199 F199 B199@0 A199@199 F199 B1@199 A1@200 F1');}
    @IsTest static void atomic(){save(401,true,false,false,'B200@0 A200@200 F199 B200@0 A200@200 F200 B1@200 A1@201 F1');}
    @IsTest static void partial(){save(401,false,true,false,'B200@0 A200@200 F199 B199@0 A199@199 F199 B200@199 A200@399 F200 B1@399 A1@400 F1');}
}`
	checkSummaryCases(t, files, 6)
}

// NATIVE flow_fault_chunks/org.tsv:50-193,250-385. An addError rejects
// one interview. A throw rejects every interview of the marker batch.
func TestSaveAttemptFlowMarkerRetry(t *testing.T) {
	for _, recoverFault := range []bool{false, true} {
		files := summaryRepairFiles()
		files[summaryRoot+"classes/Sr.cls"] = strings.Replace(files[summaryRoot+"classes/Sr.cls"], "public class Sr {", "public class Sr { public static String log='';", 1)
		summaryTrigger(files, "SrsumParent", `SrsumP__c (before update) { Sr.log+='B'+Trigger.size+' '; }`)
		summaryTrigger(files, "CheckMarker", `Account (before insert) {
    Sr.log+='F'+Trigger.size+' ';
    for(Account row:Trigger.new) {
        if(row.Name=='reject') {
            if(Sr.refuse) throw new Sr.BoomException('stop');
            row.addError('marker');
        }
        if(row.Name=='recovery') Sr.log+='C ';
    }
}`)
		fault, branch := "", ""
		if recoverFault {
			fault = `<faultConnector><targetReference>Recover</targetReference></faultConnector>`
			branch = `<recordCreates><name>Recover</name><label>Recover</label><inputAssignments><field>Name</field><value><stringValue>recovery</stringValue></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>`
		}
		files[summaryRoot+"flows/LogNames.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Log names</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label>` + fault + `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>` + branch + `
    <start><connector><targetReference>Log</targetReference></connector><object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
		src := `@IsTest private class SrTest {
    static void save(Integer width, Boolean raised,Boolean atomic, Integer accepted, String expected) {
        SrsumP__c[] rows=new SrsumP__c[]{};
        Integer bad=Math.min(width-1,199);
        for(Integer i=0;i<width;i++) rows.add(new SrsumP__c(Name=i==bad?'reject':'good'));
        insert rows; Sr.refuse=raised;
        for(SrsumP__c p:rows) p.Note__c='edit';
        try{
            Database.SaveResult[] res=Database.update(rows,atomic);
            System.assertEquals(width,res.size());
            for(Integer i=0;i<width;i++) System.assertEquals(accepted==width || (accepted>0 && i!=bad),res[i].isSuccess());
        }catch(DmlException e){System.assert(atomic && accepted==0); System.assertEquals(bad,e.getDmlIndex(0));}
        System.assertEquals(expected,Sr.log.trim());
        System.assertEquals(accepted,[SELECT COUNT() FROM SrsumP__c WHERE Note__c='edit']);
        System.assertEquals(accepted,[SELECT COUNT() FROM Account]);
    }`
		if recoverFault {
			src += `
    @IsTest static void below(){save(199,false,false,199,'B199 F199 F198 F1 C');}
    @IsTest static void full(){save(200,false,true,200,'B200 F200 F199 F1 C');}
    @IsTest static void above(){save(201,false,false,201,'B200 F200 F199 F1 C B1 F1');}
    @IsTest static void twice(){save(401,false,true,401,'B200 F200 F199 F1 C B200 F200 B1 F1');}
    @IsTest static void raised(){save(2,true,false,2,'B2 F2 F2 C C');}`
		} else {
			src += `
    @IsTest static void below(){save(199,false,false,198,'B199 F199 F198 B198 F198');}
    @IsTest static void full(){save(200,false,true,0,'B200 F200 F199');}
    @IsTest static void above(){save(201,false,false,200,'B200 F200 F199 B199 F199 B1 F1');}
    @IsTest static void twice(){save(401,false,true,0,'B200 F200 F199 B200 F200 B1 F1');}
    @IsTest static void raised(){save(2,true,false,0,'B2 F2');}`
		}
		files[summaryRoot+"classes/SrTest.cls"] = src + "\n}"
		checkSummaryCases(t, files, 5)
	}
}
