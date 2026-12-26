@IsTest
public class RvwK3cT {
    @IsTest static void run() {
        Test.startTest();
        Database.executeBatch(new RvwK3cTJ(), 1);
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
