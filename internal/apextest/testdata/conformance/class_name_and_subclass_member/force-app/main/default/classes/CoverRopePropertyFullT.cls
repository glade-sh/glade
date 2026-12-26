@IsTest
private class CoverRopePropertyFullT {
    @IsTest
    static void onlyTies() {
        Integer tied = new RopePropertyFull().tie();
        System.assertEquals(4, tied);
    }
}
