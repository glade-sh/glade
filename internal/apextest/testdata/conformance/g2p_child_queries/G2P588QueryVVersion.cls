@IsTest private without sharing class G2P588QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

        User u = QuillFixture.reader();
        PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name='QuillExtra'];
        insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=ps.Id);

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Map<String,QuillChild__c> byName = new Map<String,QuillChild__c>();
        for (QuillChild__c c : [SELECT Id,Name FROM QuillChild__c]) byName.put(c.Name,c);
        for (String label : new List<String>{'keep-B','keep-C'})
            byName.get(label).Up__c=byName.get('keep-A').Id;
        byName.get('drop').Up__c=byName.get('keep-B').Id;
        update as system new List<QuillChild__c>{byName.get('keep-B'),byName.get('keep-C'),byName.get('drop')};

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try { vals.put('sibling', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name),(SELECT Name FROM QuillDetails__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name'), new List<String>{'QuillChildren__r', 'QuillDetails__r'})); } catch (Exception err) { vals.put('sibling', err.getTypeName() + ': ' + err.getMessage()); }

        try {
            List<String> outNames = new List<String>();
            for (SObject par : Database.query('SELECT Name,(SELECT Name,(SELECT Name FROM Members__r ORDER BY Name) FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name')) {
                List<SObject> kids = par.getSObjects('QuillChildren__r');
                outNames.add((String)par.get('Name') + '=' + (kids == null ? '' :
                    QuillFixture.labels(kids,new List<String>{'Members__r'})));
            }
            vals.put('nested',String.join(outNames,'/'));
        } catch (Exception err) { vals.put('nested',err.getTypeName() + ': ' + err.getMessage()); }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
