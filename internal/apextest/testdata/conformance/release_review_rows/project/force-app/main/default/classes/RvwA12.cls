@IsTest
public class RvwA12 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.scheduleBatch(new RvwBatch(u.Id, a, false), 'rvw', 1);
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwState.dump(u.Id, a));
    }
}
