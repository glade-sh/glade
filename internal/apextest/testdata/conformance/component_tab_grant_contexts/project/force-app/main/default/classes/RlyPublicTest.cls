@IsTest public class RlyPublicTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', RlyHelper.obs(), 'OBS publicTestClass'); }
}
