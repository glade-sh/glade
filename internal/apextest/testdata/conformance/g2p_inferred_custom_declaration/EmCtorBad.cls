public class EmCtorBad {
    public EmCtorBad() {
        EmAbsent__c item;
    }
    private static void construct() {
        Object other = new EmAbsent__c();
    }
}
