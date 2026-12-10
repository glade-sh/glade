@IsTest private without sharing class G2P592QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();

            {
                Integer initialRows=Limits.getQueryRows();
                List<SObject> selected=Database.query('SELECT Name FROM QuillParent__c WITH USER_MODE ORDER BY Name');
                Integer rowDelta=Limits.getQueryRows()-initialRows;
                vals.put('parentsRows',String.valueOf(rowDelta));
                vals.put('parentsResult',String.valueOf(selected.size()));
            }

            {
                Integer initialRows=Limits.getQueryRows();
                List<SObject> selected=Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name');
                Integer rowDelta=Limits.getQueryRows()-initialRows;
                vals.put('childrenRows',String.valueOf(rowDelta));
                vals.put('childrenResult',QuillFixture.labels(selected,new List<String>{'QuillChildren__r'}));
            }

            {
                Integer initialRows=Limits.getQueryRows();
                List<SObject> selected=Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r WHERE Name=\'keep-A\') FROM QuillParent__c WITH USER_MODE ORDER BY Name');
                Integer rowDelta=Limits.getQueryRows()-initialRows;
                vals.put('visibleFilterRows',String.valueOf(rowDelta));
                vals.put('visibleFilterResult',QuillFixture.labels(selected,new List<String>{'QuillChildren__r'}));
            }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
