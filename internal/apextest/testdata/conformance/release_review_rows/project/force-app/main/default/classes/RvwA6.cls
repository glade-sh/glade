@IsTest
public class RvwA6 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        String inside;
        Test.startTest();
        System.runAs(u) { System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwSchedRun(u.Id, a, false)); Test.stopTest(); inside = 'inBlockAfterStop ' + RvwLog.dump(); }
        System.assert(false, 'OBS ' + inside + ' || afterBlock ' + RvwState.dump(u.Id, a));
    }
}
