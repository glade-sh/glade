@IsTest
public class RvwK1T {
    @IsTest static void run() {
        Map<String, Integer> p = new Map<String, Integer>{ 'a' => 1 };
        Map<String, Integer> r = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        Database.executeBatch(new RvwK1TJ('put', p.keySet()), 1);
        p.put('b', 2);
        Database.executeBatch(new RvwK1TJ('remove', r.keySet()), 1);
        r.remove('a');
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
