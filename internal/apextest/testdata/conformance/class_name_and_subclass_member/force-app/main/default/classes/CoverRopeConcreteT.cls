@IsTest
private class CoverRopeConcreteT {
    @IsTest
    static void onlyTies() {
        Integer tied = new RopeConcrete().tie();
        System.assertEquals(4, tied);
    }
}
