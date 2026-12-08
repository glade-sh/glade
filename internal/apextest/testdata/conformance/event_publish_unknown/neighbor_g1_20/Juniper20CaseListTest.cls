@IsTest
private class Juniper20CaseListTest {
    @IsTest static void observe() {
        EventBus.publish(new List<Case>{new Case()});
    }
}
