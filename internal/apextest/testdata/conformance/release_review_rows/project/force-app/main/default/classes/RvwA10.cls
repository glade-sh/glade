@IsTest
public class RvwA10 {
    public class Q implements Queueable {
        public void execute(QueueableContext c) { System.debug('RVWRAN queueable'); throw new RvwLog.BoomException('RVWRAN queueable'); }
    }
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        System.runAs(u) { System.enqueueJob(new Q()); }
    }
}
