@IsTest private without sharing class G2P591QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try { vals.put('all', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name'), new List<String>{'QuillChildren__r'})); } catch (Exception err) { vals.put('all', err.getTypeName() + ': ' + err.getMessage()); }
try { vals.put('first', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name LIMIT 1'), new List<String>{'QuillChildren__r'})); } catch (Exception err) { vals.put('first', err.getTypeName() + ': ' + err.getMessage()); }
try { vals.put('second', QuillFixture.labels(Database.query('SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name LIMIT 1 OFFSET 1'), new List<String>{'QuillChildren__r'})); } catch (Exception err) { vals.put('second', err.getTypeName() + ': ' + err.getMessage()); }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
