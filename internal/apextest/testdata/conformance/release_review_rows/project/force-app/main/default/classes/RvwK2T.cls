@IsTest
public class RvwK2T {
    @IsTest static void run() {
        Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        Database.executeBatch(new RvwK2TJ(m, m.keySet()), 1);
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
