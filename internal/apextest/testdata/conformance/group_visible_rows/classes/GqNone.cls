@IsTest(SeeAllData=false)
private class GqNone {
    @IsTest static void probe() {
        Integer n = [SELECT COUNT() FROM Group];
        System.assertEquals(0, n, 'visible=' + n);
    }
}
