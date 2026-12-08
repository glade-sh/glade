@IsTest
private class BulkPositionsTest {

    private static User actor(String grantName) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        User u = new User(ProfileId = profileId, LastName = 'Observer', Alias = 'observe',
            Username = String.valueOf(Crypto.getRandomLong()) + UserInfo.getUserEmail(),
            Email = UserInfo.getUserEmail(), TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        Id perm = [SELECT Id FROM PermissionSet WHERE Name = :grantName LIMIT 1].Id;
        insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = perm);
        return u;
    }

    private static void observe(Boolean inserting, Boolean atomic, String fault, Integer position) {
        User u = actor('BulkEditor');
        System.runAs(u) {
            List<BulkProbe__c> rows = new List<BulkProbe__c>();
            for (Integer i = 0; i < 6; i++) {
                rows.add(new BulkProbe__c(Name = 'Row' + i, Mandatory__c = 'set'));
            }
            if (!inserting) {
                Database.insert(rows, AccessLevel.SYSTEM_MODE);
            }
            if (fault == 'required') {
                rows[position].Mandatory__c = null;
            } else if (fault == 'hidden') {
                rows[position].Hidden__c = 'changed';
            }
            List<String> answer = new List<String>();
            try {
                List<Database.SaveResult> results;
                if (inserting) {
                    results = Database.insert(rows, atomic, AccessLevel.USER_MODE);
                } else {
                    results = Database.update(rows, atomic, AccessLevel.USER_MODE);
                }
                for (Database.SaveResult sr : results) {
                    String item = sr.isSuccess() ? 'ok' : 'error';
                    for (Database.Error err : sr.getErrors()) {
                        item += '|' + err.getStatusCode() + '|' + err.getMessage() + '|' + err.getFields();
                    }
                    answer.add(item);
                }
            } catch (DmlException ex) {
                String message = ex.getMessage();
                for (BulkProbe__c record : rows) {
                    if (record.Id != null) {
                        message = message.replace(String.valueOf(record.Id), '<record>');
                    }
                }
                answer.add(ex.getTypeName() + '|' + message + '|' + ex.getNumDml());
                for (Integer i = 0; i < ex.getNumDml(); i++) {
                    answer.add(ex.getDmlIndex(i) + '|' + ex.getDmlMessage(i));
                }
            }
            System.assert(false, 'OUT:' + JSON.serialize(answer));
        }
    }


    @IsTest static void insertAtomicRequired0() {
        observe(true, true, 'required', 0);
    }

    @IsTest static void insertAtomicRequired1() {
        observe(true, true, 'required', 1);
    }

    @IsTest static void insertAtomicRequired3() {
        observe(true, true, 'required', 3);
    }

    @IsTest static void insertAtomicRequired5() {
        observe(true, true, 'required', 5);
    }

    @IsTest static void insertAtomicHidden0() {
        observe(true, true, 'hidden', 0);
    }

    @IsTest static void insertAtomicHidden1() {
        observe(true, true, 'hidden', 1);
    }

    @IsTest static void insertAtomicHidden3() {
        observe(true, true, 'hidden', 3);
    }

    @IsTest static void insertAtomicHidden5() {
        observe(true, true, 'hidden', 5);
    }

    @IsTest static void insertAtomicClean0() {
        observe(true, true, 'clean', 0);
    }

    @IsTest static void insertPartialRequired0() {
        observe(true, false, 'required', 0);
    }

    @IsTest static void insertPartialRequired1() {
        observe(true, false, 'required', 1);
    }

    @IsTest static void insertPartialRequired3() {
        observe(true, false, 'required', 3);
    }

    @IsTest static void insertPartialRequired5() {
        observe(true, false, 'required', 5);
    }

    @IsTest static void insertPartialHidden0() {
        observe(true, false, 'hidden', 0);
    }

    @IsTest static void insertPartialHidden1() {
        observe(true, false, 'hidden', 1);
    }

    @IsTest static void insertPartialHidden3() {
        observe(true, false, 'hidden', 3);
    }

    @IsTest static void insertPartialHidden5() {
        observe(true, false, 'hidden', 5);
    }

    @IsTest static void insertPartialClean0() {
        observe(true, false, 'clean', 0);
    }

    @IsTest static void updateAtomicRequired0() {
        observe(false, true, 'required', 0);
    }

    @IsTest static void updateAtomicRequired1() {
        observe(false, true, 'required', 1);
    }

    @IsTest static void updateAtomicRequired3() {
        observe(false, true, 'required', 3);
    }

    @IsTest static void updateAtomicRequired5() {
        observe(false, true, 'required', 5);
    }

    @IsTest static void updateAtomicHidden0() {
        observe(false, true, 'hidden', 0);
    }

    @IsTest static void updateAtomicHidden1() {
        observe(false, true, 'hidden', 1);
    }

    @IsTest static void updateAtomicHidden3() {
        observe(false, true, 'hidden', 3);
    }

    @IsTest static void updateAtomicHidden5() {
        observe(false, true, 'hidden', 5);
    }

    @IsTest static void updateAtomicClean0() {
        observe(false, true, 'clean', 0);
    }

    @IsTest static void updatePartialRequired0() {
        observe(false, false, 'required', 0);
    }

    @IsTest static void updatePartialRequired1() {
        observe(false, false, 'required', 1);
    }

    @IsTest static void updatePartialRequired3() {
        observe(false, false, 'required', 3);
    }

    @IsTest static void updatePartialRequired5() {
        observe(false, false, 'required', 5);
    }

    @IsTest static void updatePartialHidden0() {
        observe(false, false, 'hidden', 0);
    }

    @IsTest static void updatePartialHidden1() {
        observe(false, false, 'hidden', 1);
    }

    @IsTest static void updatePartialHidden3() {
        observe(false, false, 'hidden', 3);
    }

    @IsTest static void updatePartialHidden5() {
        observe(false, false, 'hidden', 5);
    }

    @IsTest static void updatePartialClean0() {
        observe(false, false, 'clean', 0);
    }
}
