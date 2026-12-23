@IsTest private class TcrVisibleTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1 two=0', TcrHelper.hidden(), 'OBS testVisiblePrivate'); }
}
