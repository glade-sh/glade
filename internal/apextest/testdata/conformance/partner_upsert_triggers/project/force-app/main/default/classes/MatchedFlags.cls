@IsTest private class MatchedFlags {
    static Account activate() {
        Account original = new Account(Name='Active',MatchKey__c='one');
        insert original;
        original.IsPartner = true;
        update original;
        return original;
    }
    static String saved() {
        Account a = [SELECT Name,IsPartner,Description FROM Account WHERE MatchKey__c='one'];
        return a.Name+'|'+a.IsPartner+'|'+a.Description;
    }
    @IsTest static void byKey() {
        activate();
        Account edited = new Account(Name='Changed',MatchKey__c='one');
        edited.IsPartner = false;
        Account other = new Account(Name='New',MatchKey__c='two');
        List<Database.UpsertResult> replies = Database.upsert(new List<Account>{other,edited},Account.Fields.MatchKey__c,false);
        System.assert(false,replies[0].isCreated()+'|'+replies[1].isSuccess()+'|'+replies[1].isCreated()+'|'+saved());
    }
    @IsTest static void byId() {
        Account edited = activate();
        edited.Name = 'Changed';
        edited.IsPartner = false;
        List<Account> rows = new List<Account>{edited,new Account(Name='New')};
        upsert rows;
        System.assert(false,saved());
    }
    @IsTest static void dynamicWrite() {
        Account original = activate();
        Account byKey = new Account(MatchKey__c='one');
        Account byId = new Account(Id=original.Id);
        List<String> answers = new List<String>();
        for (Account row : new List<Account>{byKey,byId,original}) {
            try {
                row.put('IsPartner',false);
                answers.add('ok');
            } catch (Exception e) {
                answers.add(e.getTypeName()+' '+e.getMessage());
            }
        }
        System.assert(false,String.join(answers,'|'));
    }
}
