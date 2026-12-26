@IsTest
public class RvwA17 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwSchedRun(u.Id, a, false));
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwState.dump(u.Id, a));
    }
}
