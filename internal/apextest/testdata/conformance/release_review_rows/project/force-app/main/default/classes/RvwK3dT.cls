@IsTest
public class RvwK3dT {
    @IsTest static void run() {
        Test.startTest();
        Database.executeBatch(new RvwK3dTJ(), 1);
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
