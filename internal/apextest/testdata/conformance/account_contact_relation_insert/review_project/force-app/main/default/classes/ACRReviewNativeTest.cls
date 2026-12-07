@IsTest
private class ACRReviewNativeTest {
    @IsTest static void transitions() {
        Savepoint mark = Database.setSavepoint();
        Account a = new Account(Name='Initial');
        Account b = new Account(Name='Destination');
        insert new List<Account>{a, b};
        Contact con = new Contact(LastName='OriginallyPrivate');
        insert con;
        ACRProbeState.events.clear();
        ACRProbeState.visibility.clear();
        con.AccountId = a.Id;
        update con;
        System.assertEquals('1:BEFORE_INSERT:true,AFTER_INSERT:true', '' + ([SELECT count() FROM AccountContactRelation WHERE ContactId=:con.Id AND IsDirect=true] + ':' + String.join(ACRProbeState.events, ',')));
        System.assertEquals('CONTACT_BEFORE_UPDATE:null,BEFORE_INSERT:true:Initial,AFTER_INSERT:true:Initial,CONTACT_AFTER_UPDATE:Initial', '' + (String.join(ACRProbeState.visibility, ',')));
        ACRProbeState.events.clear();
        ACRProbeState.visibility.clear();
        con.AccountId = b.Id;
        update con;
        System.assertEquals('BEFORE_UPDATE:false,AFTER_UPDATE:false,BEFORE_INSERT:true,AFTER_INSERT:true', '' + (String.join(ACRProbeState.events, ',')));
        System.assertEquals('CONTACT_BEFORE_UPDATE:Initial,BEFORE_UPDATE:false:Destination,AFTER_UPDATE:false:Destination,BEFORE_INSERT:true:Destination,AFTER_INSERT:true:Destination,CONTACT_AFTER_UPDATE:Destination', '' + (String.join(ACRProbeState.visibility, ',')));
        ACRProbeState.events.clear();
        ACRProbeState.visibility.clear();
        con.AccountId = a.Id;
        update con;
        System.assertEquals('BEFORE_UPDATE:false,AFTER_UPDATE:false,BEFORE_UPDATE:true,AFTER_UPDATE:true', '' + (String.join(ACRProbeState.events, ',')));
        System.assertEquals('CONTACT_BEFORE_UPDATE:Destination,BEFORE_UPDATE:false:Initial,AFTER_UPDATE:false:Initial,BEFORE_UPDATE:true:Initial,AFTER_UPDATE:true:Initial,CONTACT_AFTER_UPDATE:Initial', '' + (String.join(ACRProbeState.visibility, ',')));
        Contact isolated = new Contact(LastName='Isolated', AccountId=a.Id);
        insert isolated;
        ACRProbeState.events.clear();
        ACRProbeState.visibility.clear();
        isolated.AccountId = null;
        update isolated;
        System.assertEquals('BEFORE_DELETE:true,AFTER_DELETE:true', '' + (String.join(ACRProbeState.events, ',')));
        System.assertEquals('CONTACT_BEFORE_UPDATE:Initial,BEFORE_DELETE:true:null,AFTER_DELETE:true:null,CONTACT_AFTER_UPDATE:null', '' + (String.join(ACRProbeState.visibility, ',')));
        Database.rollback(mark);
    }
    @IsTest static void failure() {
        Savepoint mark = Database.setSavepoint();
        Account a = new Account(Name='PrimaryForFailure');
        insert a;
        try {
            insert new List<Contact>{new Contact(LastName='PrivateFirst'), new Contact(LastName='ThrowFromRelationship', AccountId=a.Id)};
            System.assert(false, 'The relationship trigger must reject the second Contact');
        } catch (DmlException e) {
            System.assertEquals('1:1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:true:true', '' + (e.getNumDml() + ':' + e.getDmlIndex(0) + ':' + e.getDmlStatusCode(0) + ':' + e.getDmlMessage(0).contains('Intentional relationship trigger failure') + ':' + (e.getDmlId(0) == null)));
        }
        System.assertEquals('0', '' + ([SELECT count() FROM Contact WHERE LastName IN ('PrivateFirst','ThrowFromRelationship')]));
        Database.rollback(mark);
    }
}
