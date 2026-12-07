@IsTest
private class ContactLoopProbeTest {
    @IsTest static void lookup_zero() {
        System.assert(false, 'OBS|' + ContactLoopProbe.observe(false, false));
    }
    @IsTest static void lookup_one() {
        System.assert(false, 'OBS|' + ContactLoopProbe.observe(false, true));
    }
    @IsTest static void bypass_zero() {
        System.assert(false, 'OBS|' + ContactLoopProbe.observe(true, false));
    }
    @IsTest static void bypass_one() {
        System.assert(false, 'OBS|' + ContactLoopProbe.observe(true, true));
    }
}
