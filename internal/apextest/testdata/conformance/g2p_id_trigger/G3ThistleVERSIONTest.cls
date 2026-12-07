@IsTest
private class G3ThistleVERSIONTest {
    @IsTest
    static void capture() {
        Account seed = new Account(Name='G3 Thistle VERSION');
        insert seed;
        Account captured = [SELECT Description FROM Account WHERE Id = :seed.Id];
        System.assert(false, 'G3OUT=' + captured.Description);
    }
}
