@IsTest
public class RvwA9 {
    @IsTest static void run() {
        Id a = UserInfo.getUserId();
        User u = RvwWho.setup();
        System.runAs(u) { Database.executeBatch(new RvwBatch(u.Id, a, true), 1); }
    }
}
