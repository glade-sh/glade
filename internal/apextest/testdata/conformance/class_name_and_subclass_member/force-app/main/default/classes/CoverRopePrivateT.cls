@IsTest
private class CoverRopePrivateT {
    @IsTest
    static void onlyTies() {
        Integer tied = new RopePrivate().tie();
        System.assertEquals(4, tied);
    }
}
