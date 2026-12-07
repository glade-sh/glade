@IsTest
private class TaskLinkProbeTest {
    @TestSetup
    static void seed() {
        TaskLinkProbe.run();
    }

    @IsTest
    static void savedTypes() {
        System.assertEquals(5, [SELECT COUNT() FROM AssessmentTask WHERE Name='Synthetic task' AND TaskType='Other']);
        System.assertEquals(1, [SELECT COUNT() FROM AssessmentTask WHERE Name='Synthetic task' AND TaskType='InventoryCheck']);
    }
}
