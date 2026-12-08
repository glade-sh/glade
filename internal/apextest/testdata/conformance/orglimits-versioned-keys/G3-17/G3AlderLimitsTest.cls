@IsTest
private class G3AlderLimitsTest {
    @IsTest
    static void capture() {
        Account seed = new Account(Name='G3 Alder');
        insert seed;
        Test.startTest();
        G3AlderLimits.capture(seed.Id);
        Test.stopTest();
        Account captured = [SELECT Description FROM Account WHERE Id = :seed.Id];
        System.assert(false, 'G3OUT=' + captured.Description);
    }
}
