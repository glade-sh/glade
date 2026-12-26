@IsTest
public class RvwK1S {
    @IsTest static void run() {
        Map<String, Integer> p = new Map<String, Integer>{ 'a' => 1 };
        Map<String, Integer> r = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        System.schedule('rvw1', '0 0 0 1 1 ? 2035', new RvwK1SJ('put', p.keySet()));
        p.put('b', 2);
        System.schedule('rvw2', '0 0 0 1 1 ? 2035', new RvwK1SJ('remove', r.keySet()));
        r.remove('a');
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
