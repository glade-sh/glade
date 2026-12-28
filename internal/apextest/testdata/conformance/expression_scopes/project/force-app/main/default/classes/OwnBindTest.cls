@IsTest private class OwnBindTest {
    @IsTest static void read() {
        Account first = new Account(Name = 'bind');
        insert first;
        Account second = new Account(Name = 'bind');
        insert second;
        System.assertEquals('0', [SELECT Description FROM Account WHERE Id = :first.Id].Description);
        System.assertEquals('1', [SELECT Description FROM Account WHERE Id = :second.Id].Description);
    }
}
