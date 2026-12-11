@IsTest private class G2FieldsCaller__API__ {
    @IsTest static void helperFields() {
        System.assert(false, 'G2P21|' + G2FieldsHelper__API__.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5'));
    }
    @IsTest static void helperAccept() {
        System.assert(false, 'G2P21|' + G2FieldsHelper__API__.query('SELECT Id FROM Account LIMIT 5'));
    }
    @IsTest static void helperReject() {
        System.assert(false, 'G2P21|' + G2FieldsHelper__API__.query('SELECT G2pAbsent__c FROM Account LIMIT 5'));
    }
    @IsTest static void triggerFields() {
        Account a = new Account(Name='G2FieldsTrigger__API__', Description='SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
        insert a;
        Account stored = [SELECT Description FROM Account WHERE Id = :a.Id];
        System.assert(false, 'G2P21|' + stored.Description);
    }
    @IsTest static void triggerAccept() {
        Account a = new Account(Name='G2FieldsTrigger__API__', Description='SELECT Id FROM Account LIMIT 5');
        insert a;
        Account stored = [SELECT Description FROM Account WHERE Id = :a.Id];
        System.assert(false, 'G2P21|' + stored.Description);
    }
    @IsTest static void triggerReject() {
        Account a = new Account(Name='G2FieldsTrigger__API__', Description='SELECT G2pAbsent__c FROM Account LIMIT 5');
        insert a;
        Account stored = [SELECT Description FROM Account WHERE Id = :a.Id];
        System.assert(false, 'G2P21|' + stored.Description);
    }
}
