@IsTest private without sharing class G2P589QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

        User u = QuillFixture.reader();
        PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name='QuillExtra'];
        insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=ps.Id);

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Contact parentContact = new Contact(LastName='Parent',OwnerId=reader.Id);
        insert parentContact;
        insert new List<Case>{
            new Case(Subject='visible',Status='New',Origin='Phone',ContactId=parentContact.Id,OwnerId=reader.Id),
            new Case(Subject='hidden',Status='New',Origin='Phone',ContactId=parentContact.Id)
        };
        Map<Id,String> caseLabels = new Map<Id,String>();
        for (Case entry : [SELECT Id,Subject FROM Case]) caseLabels.put(entry.Id,entry.Subject);

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try { vals.put('private-and-controlled', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name),(SELECT Name FROM QuillDetails__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name'), new List<String>{'QuillChildren__r', 'QuillDetails__r'})); } catch (Exception err) { vals.put('private-and-controlled', err.getTypeName() + ': ' + err.getMessage()); }

        try {
            List<Case> direct=Database.query('SELECT Id FROM Case WITH USER_MODE');
            List<String> subjects=new List<String>();
            for (Case c:direct) subjects.add(caseLabels.get(c.Id));
            subjects.sort();
            vals.put('standardDirect',String.join(subjects,','));
            String relationship;
            for (Schema.ChildRelationship rel : Contact.SObjectType.getDescribe().getChildRelationships()) {
                if (rel.getChildSObject()==Case.SObjectType && rel.getField()==Case.ContactId) {
                    relationship=rel.getRelationshipName();
                    break;
                }
            }
            vals.put('standardRelationship',relationship);
            List<Contact> parents=Database.query('SELECT Id,(SELECT Id FROM '+relationship+') FROM Contact WITH USER_MODE');
            List<String> observed=new List<String>();
            for (Contact c:parents) for (Case entry:c.Cases) observed.add(caseLabels.get(entry.Id));
            observed.sort();
            vals.put('standardProjected',String.join(observed,','));
        } catch (Exception err) { vals.put('standardProjected',err.getTypeName()+': '+err.getMessage()); }

        }

        QuillFixture.shareChild(reader.Id);
        System.runAs(reader) {
            vals.put('sharedDirect',String.valueOf(Database.countQuery('SELECT count() FROM QuillChild__c WITH USER_MODE')));
            try { vals.put('manualShare', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name'), new List<String>{'QuillChildren__r'})); } catch (Exception err) { vals.put('manualShare', err.getTypeName() + ': ' + err.getMessage()); }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
