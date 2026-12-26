@IsTest
public class RvwK2S {
    @IsTest static void run() {
        Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwK2SJ(m, m.keySet()));
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
