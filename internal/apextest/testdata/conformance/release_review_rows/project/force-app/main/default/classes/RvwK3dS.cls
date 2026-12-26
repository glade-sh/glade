@IsTest
public class RvwK3dS {
    @IsTest static void run() {
        Test.startTest();
        System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwK3dSJ());
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
