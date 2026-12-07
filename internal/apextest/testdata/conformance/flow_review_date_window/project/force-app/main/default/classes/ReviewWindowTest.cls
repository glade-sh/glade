@IsTest
private class ReviewWindowTest {
    @IsTest static void observe() {
        Date reference = Date.today();
        for (Integer daysAhead : new List<Integer>{364, 365, 366, 1000}) {
            Account seed = new Account(Name = 'Window probe', ReviewDate__c = reference);
            insert seed;
            Date attempted = reference.addDays(daysAhead);
            Account edited = new Account(Id = seed.Id, ReviewDate__c = attempted);
            System.debug('WINDOW_BEGIN|' + daysAhead);
            Database.SaveResult result = Database.update(edited, false);
            System.assertEquals(seed.Id, result.getId(), 'SaveResult ID at offset ' + daysAhead);
            Account stored = [SELECT ReviewDate__c FROM Account WHERE Id = :seed.Id];
            List<String> errors = new List<String>();
            for (Database.Error issue : result.getErrors()) {
                errors.add(issue.getStatusCode() + '|' + issue.getMessage() + '|' + String.join(issue.getFields(), ','));
            }
            System.debug('WINDOW_ROW|' + daysAhead + '|' + String.valueOf(reference) +
                '|' + String.valueOf(attempted) + '|' + result.isSuccess() + '|' +
                String.valueOf(stored.ReviewDate__c) + '|' + String.join(errors, ';'));
        }
    }

    @IsTest static void observeBlankCutoff() {
        Date reference = Date.today();
        Account seed = new Account(Name = 'Blank cutoff probe');
        insert seed;
        for (Integer daysAhead : new List<Integer>{null, 0, 366, 1000}) {
            Date attempted = daysAhead == null ? null : reference.addDays(daysAhead);
            Account edited = new Account(Id = seed.Id, ReviewDate__c = attempted);
            Database.SaveResult result = Database.update(edited, false);
            System.assertEquals(seed.Id, result.getId(), 'SaveResult ID with a blank cutoff');
            Account stored = [SELECT ReviewDate__c FROM Account WHERE Id = :seed.Id];
            List<String> errors = new List<String>();
            for (Database.Error issue : result.getErrors()) {
                errors.add(issue.getStatusCode() + '|' + issue.getMessage() + '|' + String.join(issue.getFields(), ','));
            }
            System.debug('WINDOW_ROW|' + String.valueOf(daysAhead) + '|' + String.valueOf(reference) +
                '|' + String.valueOf(attempted) + '|' + result.isSuccess() + '|' +
                String.valueOf(stored.ReviewDate__c) + '|' + String.join(errors, ';'));
        }
    }
}
