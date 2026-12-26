@IsTest
public class RvwA18 {
    public class Job implements Schedulable {
        public void execute(SchedulableContext c) { RvwLog.put('sched:inner'); }
    }
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.schedule('rvw', '0 0 0 1 1 ? 2035', new Job());
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwState.dump(u.Id, a));
    }
}
