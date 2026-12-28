@IsTest
private class ScopeTest {
    @IsTest static void identity() {
        insert new Account(Name = 'identity');
        System.assert(false, 'OBS|' + Keep.log + '|' + T.check(T.make()) + '|END');
    }
    @IsTest static void writes() {
        insert new Account(Name = 'writes');
        System.assert(false, 'OBS|' + Keep.log + '|END');
    }
    @IsTest static void retain() {
        insert new Account(Name = 'retain');
        String one = Keep.inspect(Keep.saved);
        String two = Keep.inspect(Keep.items[0]);
        System.assert(false, 'OBS|' + Keep.log + '|' + one + '|' + two + '|END');
    }
    @IsTest static void queue() {
        Test.startTest();
        insert new Account(Name = 'queue');
        Test.stopTest();
        List<Contact> rows = [SELECT Description FROM Contact WHERE LastName = 'observed'];
        System.assert(false, 'OBS|' + rows.size() + ':' + (rows.isEmpty() ? 'none' : rows[0].Description) + '|END');
    }
}
