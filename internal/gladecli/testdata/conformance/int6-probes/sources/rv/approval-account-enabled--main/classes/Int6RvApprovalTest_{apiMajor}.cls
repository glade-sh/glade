@IsTest
private class Int6RvApprovalTest_{apiMajor} {
    private static Account account() {
        Account row = new Account(Name='INT6 RV Approval');
        insert row;
        return row;
    }

    private static List<Account> accounts() {
        List<Account> rows = new List<Account>{
            new Account(Name='INT6 RV First'),
            new Account(Name='INT6 RV Second')
        };
        insert rows;
        return rows;
    }

    private static void start(String marker) {
        System.debug(marker + 'before');
    }

    private static void exception(String marker, Exception fault) {
        String preferenceMessage = 'Apex approval lock/unlock api preference not enabled.';
        Boolean preference = fault.getMessage() == preferenceMessage;
        System.debug(marker + 'exception|' + fault.getTypeName() + '|preference=' + preference);
    }

    private static void lockResult(String marker, Approval.LockResult result, Id expected) {
        writeResult(marker, result.isSuccess(), result.getId(), expected, result.getErrors());
    }

    private static void unlockResult(String marker, Approval.UnlockResult result, Id expected) {
        writeResult(marker, result.isSuccess(), result.getId(), expected, result.getErrors());
    }

    private static void writeResult(String marker, Boolean success, Id actual, Id expected, List<Database.Error> errors) {
        List<String> codes = new List<String>();
        for (Database.Error error : errors) {
            codes.add(String.valueOf(error.getStatusCode()));
        }
        System.debug(marker + 'result|' + success + '|idMatches=' + (actual == expected) +
            '|errors=' + String.join(codes, ','));
    }

    @IsTest
    static void lockAccountPartial() {
        Account row = account();
        String marker = 'INT6|approval-account-false|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row, false);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockAccountAll() {
        Account row = account();
        String marker = 'INT6|approval-account-true|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row, true);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockLeadSingle() {
        Lead row = new Lead(LastName='Probe', Company='INT6 RV');
        insert row;
        String marker = 'INT6|approval-lead-single|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockLeadAll() {
        Lead row = new Lead(LastName='Probe', Company='INT6 RV');
        insert row;
        String marker = 'INT6|approval-lead-true|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row, true);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockContactSingle() {
        Contact row = new Contact(LastName='Probe');
        insert row;
        String marker = 'INT6|approval-contact-single|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockContactAll() {
        Contact row = new Contact(LastName='Probe');
        insert row;
        String marker = 'INT6|approval-contact-true|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row, true);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockId() {
        Account row = account();
        String marker = 'INT6|approval-id|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row.Id);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockIdList() {
        List<Account> rows = accounts();
        String marker = 'INT6|approval-list-id|';
        start(marker);
        try {
            List<Approval.LockResult> results = Approval.lock(new List<Id>{rows[0].Id, rows[1].Id});
            for (Integer i = 0; i < results.size(); i++) {
                lockResult(marker + i + '|', results[i], rows[i].Id);
            }
            System.debug(marker + 'count|' + results.size());
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockSObjectList() {
        List<Account> rows = accounts();
        try {
            Approval.lock(new List<SObject>{rows[0], rows[1]});
        } catch (System.TypeException fault) {
            System.assertEquals('Unexpected list type: SObject', fault.getMessage());
            return;
        }
        System.assert(false, 'Expected TypeException from a generic SObject list');
    }

    @IsTest
    static void lockOpportunity() {
        Opportunity row = new Opportunity(
            Name='INT6 RV', StageName='Prospecting', CloseDate=Date.today().addDays(1)
        );
        insert row;
        String marker = 'INT6|approval-opportunity|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockCustom() {
        Int6RvApproval__c row = new Int6RvApproval__c(Name='INT6 RV');
        insert row;
        String marker = 'INT6|approval-custom|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void unlockAccount() {
        Account row = account();
        String marker = 'INT6|approval-unlock-account|';
        start(marker);
        try {
            Approval.UnlockResult result = Approval.unlock(row);
            unlockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void unlockId() {
        Account row = account();
        String marker = 'INT6|approval-unlock-id|';
        start(marker);
        try {
            Approval.UnlockResult result = Approval.unlock(row.Id);
            unlockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void unlockIdList() {
        List<Account> rows = accounts();
        String marker = 'INT6|approval-unlock-list-id|';
        start(marker);
        try {
            List<Approval.UnlockResult> results = Approval.unlock(new List<Id>{rows[0].Id, rows[1].Id}, false);
            for (Integer i = 0; i < results.size(); i++) {
                unlockResult(marker + i + '|', results[i], rows[i].Id);
            }
            System.debug(marker + 'count|' + results.size());
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void unlockSObjectList() {
        List<Account> rows = accounts();
        try {
            Approval.unlock(new List<SObject>{rows[0], rows[1]}, false);
        } catch (System.TypeException fault) {
            System.assertEquals('Unexpected list type: SObject', fault.getMessage());
            return;
        }
        System.assert(false, 'Expected TypeException from a generic SObject list');
    }

    @IsTest
    static void isLockedAccount() {
        Account row = account();
        String marker = 'INT6|approval-islocked-account|';
        start(marker);
        try {
            Boolean locked = Approval.isLocked(row);
            System.debug(marker + 'locked|' + locked);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void isLockedId() {
        Account row = account();
        String marker = 'INT6|approval-islocked-id|';
        start(marker);
        try {
            Boolean locked = Approval.isLocked(row.Id);
            System.debug(marker + 'locked|' + locked);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void isLockedIdList() {
        List<Account> rows = accounts();
        String marker = 'INT6|approval-islocked-list-id|';
        start(marker);
        try {
            Map<Id, Boolean> locked = Approval.isLocked(new List<Id>{rows[0].Id, rows[1].Id});
            for (Integer i = 0; i < rows.size(); i++) {
                System.debug(marker + i + '|locked|' + locked.get(rows[i].Id));
            }
            System.debug(marker + 'count|' + locked.size());
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void isLockedSObjectList() {
        List<Account> rows = accounts();
        String marker = 'INT6|approval-islocked-list-sobject|';
        start(marker);
        try {
            Map<Id, Boolean> locked = Approval.isLocked(new List<SObject>{rows[0], rows[1]});
            for (Integer i = 0; i < rows.size(); i++) {
                System.debug(marker + i + '|locked|' + locked.get(rows[i].Id));
            }
            System.debug(marker + 'count|' + locked.size());
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockAccountEnabled() {
        Account row = account();
        String marker = 'INT6|approval-account-enabled|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }

    @IsTest
    static void lockUnsavedControl() {
        Account row = new Account(Name='INT6 RV unsaved');
        String marker = 'INT6|approval-invalid-enabled|';
        start(marker);
        try {
            Approval.LockResult result = Approval.lock(row);
            lockResult(marker, result, row.Id);
        } catch (Exception fault) {
            exception(marker, fault);
        }
    }
}
