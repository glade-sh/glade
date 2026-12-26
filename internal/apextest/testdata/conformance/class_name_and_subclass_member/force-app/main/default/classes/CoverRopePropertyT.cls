@IsTest
private class CoverRopePropertyT {
    @IsTest
    static void onlyTies() {
        Integer tied = new RopeProperty().tie();
        System.assertEquals(4, tied);
    }
}
