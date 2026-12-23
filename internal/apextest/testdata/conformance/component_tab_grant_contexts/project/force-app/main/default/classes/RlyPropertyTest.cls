@IsTest private class RlyPropertyTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', RlyHelper.prop, 'OBS staticProperty'); }
}
