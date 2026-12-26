@IsTest
public class RvwD2 {
    public class Q implements Queueable {
        Id a; Id p;
        public Q(Id a, Id p) { this.a = a; this.p = p; }
        public void execute(QueueableContext c) {
            String s = see(a, p);
            System.debug('RVWRAN ' + s);
            throw new RvwLog.BoomException('RAN ' + s);
        }
    }
    public static String see(Id a, Id p) {
        Id me = UserInfo.getUserId();
        return 'creator=' + (me == a) + ' null=' + (me == null) + ' stdProfile=' + (UserInfo.getProfileId() == p) + ' type=' + UserInfo.getUserType();
    }
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.make('x');
        Id p = u.ProfileId;
        String inside;
        String r = 'no-run';
        try {
            Test.startTest();
            System.runAs(u) { inside = see(a, p) + ' idIsNull=' + (UserInfo.getUserId() == null); System.enqueueJob(new Q(a, p)); }
        u.Id = UserInfo.getUserId();
            Test.stopTest();
        } catch (Exception e) { r = e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS inside[' + inside + '] job[' + r + ']');
    }
}
