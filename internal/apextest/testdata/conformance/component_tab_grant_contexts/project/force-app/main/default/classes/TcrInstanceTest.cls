@IsTest private class TcrInstanceTest {
    @IsTest static void probe() { System.assertEquals('rly=2 other=1 two=1', new TcrHelper().inst(), 'OBS instanceMethod'); }
}
