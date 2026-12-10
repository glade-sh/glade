@IsTest private without sharing class G2P584QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try { vals.put('inline', QuillFixture.labels([SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name], new List<String>{'QuillChildren__r'})); } catch (Exception err) { vals.put('inline', err.getTypeName() + ': ' + err.getMessage()); }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
