@IsTest
private class UnrelatedThingTest {
    @IsTest
    static void twiceDoubles() {
        System.assertEquals(4, UnrelatedThing.twice(2));
    }
}
