@IsTest
public class RvwA7 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.runAs(u) { System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwSchedRun(u.Id, a, true)); }
    }
}
