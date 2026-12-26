@IsTest
public class RvwA16 {
    public class Q implements Queueable {
        Id u; Id a;
        public Q(Id u, Id a) { this.u = u; this.a = a; }
        public void execute(QueueableContext c) { RvwLog.put('queueable:who=' + RvwWho.who(u, a)); }
    }
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        Test.startTest();
        System.runAs(u) { System.enqueueJob(new Q(u.Id, a)); }
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwState.dump(u.Id, a));
    }
}
