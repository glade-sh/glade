@IsTest private class ParentControl {
    @IsTest static void accountLookup(){
        Account a=new Account(Name='Alpha',ProbeKey__c='single'); insert as system a;
        Contact c=new Contact(LastName='control',Account=new Account(ProbeKey__c='single'));
        insert as system c;
        System.assertEquals(a.Id,[SELECT AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE].AccountId);
    }
    @IsTest static void otherLookup(){
        Account a=new Account(Name='Alpha',ProbeKey__c='single'); insert as system a;
        Contact c=new Contact(LastName='control',Alternate__r=new Account(ProbeKey__c='single'));
        insert as system c;
        System.assertEquals(a.Id,[SELECT Alternate__c FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE].Alternate__c);
    }
}
