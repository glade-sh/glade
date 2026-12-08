public class PIReviewParentProbe {
    public static String observe(Boolean externalKey, Boolean withRefusal, Boolean withRename) {
        Account parent = new Account(Name = withRename ? 'PI review original' : 'PI review unchanged');
        Account reference = new Account(Name = parent.Name);
        if (externalKey) {
            parent.PIReviewKey__c = 'original';
            reference = new Account(PIReviewKey__c = parent.PIReviewKey__c);
        }
        Contact child = new Contact(LastName = 'PI review child', Account = reference);
        SObject refused = Schema.getGlobalDescribe().get('ChatterExtension').newSObject();
        Savepoint sp = Database.setSavepoint();
        List<SObject> rows = new List<SObject>{parent};
        if (withRefusal) rows.add(refused);
        rows.add(child);
        List<Database.SaveResult> saves = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
        Id parentId = saves[0].getId();
        Id childId = saves[saves.size() - 1].getId();
        List<Account> parents = [SELECT Name FROM Account WHERE Id = :parentId];
        List<Contact> children = [SELECT AccountId FROM Contact WHERE Id = :childId];
        String result = 'key=' + (externalKey ? 'external' : 'name')
            + '|parent=' + saves[0].isSuccess()
            + '|refused=' + (withRefusal && !saves[1].isSuccess())
            + '|child=' + saves[saves.size() - 1].isSuccess()
            + '|parentCount=' + parents.size() + '|childCount=' + children.size()
            + '|linked=' + (!children.isEmpty() && children[0].AccountId == parentId)
            + '|renamed=' + (!parents.isEmpty() && parents[0].Name == 'PI review renamed');
        for (Database.SaveResult save : saves) {
            for (Database.Error failure : save.getErrors()) {
                result += '|status=' + failure.getStatusCode() + ':' + failure.getFields();
                if (!externalKey && failure.getStatusCode() == StatusCode.INVALID_FIELD) result += '|detail=' + failure.getMessage();
            }
        }
        Database.rollback(sp);
        return result;
    }

    public static String duplicates() {
        String email = 'review@example.invalid';
        Savepoint sp = Database.setSavepoint();
        List<Database.SaveResult> saved = Database.insert(new List<SObject>{
            new Contact(LastName='PIBlockFirst', Email=email),
            new Account(Name='PI duplicate middle'),
            new Contact(LastName='PIBlockSecond', Email=email)
        }, false, AccessLevel.SYSTEM_MODE);
        Database.SaveResult outside = Database.insert(new Contact(LastName='PIBlockThird', Email=email), false, AccessLevel.SYSTEM_MODE);
        String result = 'duplicate=' + saved[0].isSuccess() + ',' + saved[1].isSuccess() + ',' + saved[2].isSuccess()
            + '|thirdStatus=' + (saved[2].isSuccess() ? 'saved' : String.valueOf(saved[2].getErrors()[0].getStatusCode()))
            + '|custom=' + (!saved[2].isSuccess() && saved[2].getErrors()[0].getMessage().contains('Synthetic duplicate'))
            + '|trigger=' + [SELECT COUNT() FROM Account WHERE Name='PI duplicate middle trigger']
            + '|separate=' + (outside.isSuccess() ? 'saved' : String.valueOf(outside.getErrors()[0].getStatusCode()));
        Database.rollback(sp);
        return result;
    }
    public static String retry() {
        Account survivor = new Account(Name='PI retry survivor');
        List<Account> rows = new List<Account>{survivor, new Account()};
        List<Database.SaveResult> saved = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
        return 'retry=' + saved[0].isSuccess() + ',' + saved[1].isSuccess()
            + '|id=' + (survivor.Id != null) + ',' + (rows[0].Id != null)
            + '|count=' + [SELECT COUNT() FROM Account WHERE Name='PI retry survivor']
            + '|errors=' + (saved[0].isSuccess() ? 'none' : String.valueOf(saved[0].getErrors()[0].getStatusCode()))
            + ',' + (saved[1].isSuccess() ? 'none' : String.valueOf(saved[1].getErrors()[0].getStatusCode()));
    }
}
