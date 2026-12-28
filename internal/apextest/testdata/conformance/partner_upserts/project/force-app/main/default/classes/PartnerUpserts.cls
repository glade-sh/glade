@IsTest private with sharing class PartnerUpserts {
    static List<Account> setupRows() {
        List<Account> rows = new List<Account>{
            new Account(Name='Active',MatchKey__c='one'),
            new Account(Name='Inactive',MatchKey__c='two')
        };
        insert rows;
        rows[0].IsPartner = true;
        update rows[0];
        return rows;
    }
    static String readBack() {
        List<String> values = new List<String>();
        for (Account a : [SELECT Name,IsPartner FROM Account ORDER BY Name]) {
            values.add(a.Name+'='+a.IsPartner);
        }
        return String.join(values,';');
    }
    @IsTest static void byId() {
        List<Account> rows = setupRows();
        rows[0].Name = 'Changed';
        rows[0].IsPartner = false;
        rows[1].put('IsPartner',false);
        rows.add(new Account(Name='New'));
        upsert rows;
        System.assert(false,readBack());
    }
    @IsTest static void byKey() {
        setupRows();
        Account edited = new Account(Name='Changed',MatchKey__c='one');
        edited.put('IsPartner',false);
        List<Database.UpsertResult> results = Database.upsert(
            new List<Account>{new Account(Name='New',MatchKey__c='three'),edited},
            Account.Fields.MatchKey__c,false);
        System.assert(false,results[0].isCreated()+'|'+results[1].isSuccess()+'|'+results[1].isCreated()+'|'+readBack());
    }
}
