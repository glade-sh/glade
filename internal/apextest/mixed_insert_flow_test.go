package apextest

import "testing"

func TestSeparateInsertsFlowSeesOnlyEarlierRows(t *testing.T) {
	files := map[string]string{"force-app/main/default/flows/MarkContacts.flow-meta.xml": `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>62.0</apiVersion><label>Mark contacts</label><processType>AutoLaunchedFlow</processType>
        <recordUpdates><name>Mark</name><label>Mark</label><filterLogic>and</filterLogic>
        <filters><field>LastName</field><operator>EqualTo</operator><value><stringValue>b</stringValue></value></filters>
        <inputAssignments><field>Description</field><value><stringValue>seen</stringValue></value></inputAssignments>
        <object>Contact</object></recordUpdates>
        <start><connector><targetReference>Mark</targetReference></connector>
        <object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start>
        <status>Active</status></Flow>`}
	checkApexStatements(t, "62.0", map[string]string{}, files, `
        Contact earlier = new Contact(LastName='b');
        Contact later = new Contact(LastName='b');
        insert earlier;
        insert new Account(Name='a');
        insert later;
        System.assertEquals('seen', [SELECT Description FROM Contact WHERE Id=:earlier.Id].Description);
        System.assertEquals(null, [SELECT Description FROM Contact WHERE Id=:later.Id].Description);
    `)
}

// These mixed lists pin the behavior of v0.5.3.
func TestMixedInsertForwardLookupByName(t *testing.T) {
	const base = "force-app/main/default/objects/"
	files := map[string]string{
		base + "Parent__c/Parent__c.object-meta.xml": `<CustomObject><label>Parent</label>
        <nameField><label>Parent Name</label><type>Text</type></nameField></CustomObject>`,
		base + "Child__c/Child__c.object-meta.xml": `<CustomObject><label>Child</label>
        <nameField><label>Child Name</label><type>Text</type></nameField></CustomObject>`,
		base + "Child__c/fields/Parent__c.field-meta.xml": `<CustomField>
        <fullName>Parent__c</fullName><label>Parent</label><type>Lookup</type>
        <referenceTo>Parent__c</referenceTo><relationshipName>Children</relationshipName>
        <required>true</required></CustomField>`,
	}
	checkApexStatements(t, "62.0", map[string]string{}, files, `
        insert new List<SObject>{
            new Child__c(Name='c', Parent__r=new Parent__c(Name='p')),
            new Parent__c(Name='p')
        };
        Parent__c parent = [SELECT Id FROM Parent__c WHERE Name='p'];
        System.assertEquals(parent.Id, [SELECT Parent__c FROM Child__c WHERE Name='c'].Parent__c);
    `)
}

func TestMixedInsertBeforeSaveFlowCheckboxErrorIndex(t *testing.T) {
	const base = "force-app/main/default/"
	files := map[string]string{
		base + "objects/Account/fields/Flag__c.field-meta.xml": `<CustomField>
        <fullName>Flag__c</fullName><label>Flag</label><type>Checkbox</type>
        <defaultValue>false</defaultValue></CustomField>`,
		base + "flows/MarkAccount.flow-meta.xml": `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>62.0</apiVersion><label>Mark account</label><processType>AutoLaunchedFlow</processType>
        <assignments><name>Mark</name><label>Mark</label>
        <assignmentItems><assignToReference>$Record.Description</assignToReference><operator>Assign</operator>
        <value><stringValue>seen</stringValue></value></assignmentItems></assignments>
        <start><connector><targetReference>Mark</targetReference></connector>
        <object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordBeforeSave</triggerType></start>
        <status>Active</status></Flow>`,
	}
	checkApexStatements(t, "62.0", map[string]string{}, files, `
        try {
            insert new List<SObject>{
                new Contact(LastName='c'),
                new Account(Name='a', Flag__c=null)
            };
            System.assert(false, 'Expected the null checkbox to fail');
        } catch (DmlException e) {
            System.assertEquals('INVALID_TYPE_ON_FIELD_IN_RECORD', e.getDmlStatusCode(0));
            System.assertEquals(1, e.getDmlIndex(0));
            System.assert(e.getMessage().contains('row 1'), e.getMessage());
        }
    `)
}

func TestMixedInsertWorkOrderPricebookConflict(t *testing.T) {
	checkApexStatements(t, "62.0", map[string]string{}, nil, `
        Pricebook2 book = new Pricebook2(Name='Service', IsActive=true);
        insert book;
        WorkOrder w = new WorkOrder(Subject='Repair', Pricebook2Id=book.Id);
        insert w;
        Product2 product = new Product2(Name='Part', IsActive=true);
        insert product;
        Id standard = Test.isRunningTest() ? Test.getStandardPricebookId()
            : [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=standard, Product2Id=product.Id,
            UnitPrice=1, IsActive=true);
        insert entry;
        Database.SaveResult[] results = Database.insert(new List<SObject>{
            new WorkOrderLineItem(WorkOrderId=w.Id),
            new Account(Name='separator'),
            new WorkOrderLineItem(WorkOrderId=w.Id, PricebookEntryId=entry.Id)
        }, false);
        System.assertEquals(3, results.size());
        System.assert(results[1].isSuccess());
        for (Integer i : new List<Integer>{0, 2}) {
            System.assertEquals(false, results[i].isSuccess());
            Database.Error err = results[i].getErrors()[0];
            System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, err.getStatusCode());
            System.assertEquals(new List<String>{'PricebookEntryId'}, err.getFields());
        }
        System.assertEquals(0, [SELECT count() FROM WorkOrderLineItem WHERE WorkOrderId=:w.Id]);
    `)
}
