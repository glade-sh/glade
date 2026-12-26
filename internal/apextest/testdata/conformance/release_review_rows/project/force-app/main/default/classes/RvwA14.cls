@IsTest
public class RvwA14 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.runAs(u) { Database.executeBatch(new RvwBatch(u.Id, a, false)); }
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwState.dump(u.Id, a));
    }
}
