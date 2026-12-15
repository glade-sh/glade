@IsTest
public class EmHelperBad {
    private static void helper() {
        EmAbsent__c item;
    }
    @IsTest static void verify() { helper(); }
    private static void construct() {
        Object other = new EmAbsent__c();
    }
}
