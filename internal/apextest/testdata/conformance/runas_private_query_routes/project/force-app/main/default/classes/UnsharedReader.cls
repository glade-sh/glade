public without sharing class UnsharedReader {
    public static Integer rows() {
        return [SELECT COUNT() FROM Priv__c];
    }
    public static Integer userRows() {
        return [SELECT COUNT() FROM Priv__c WITH USER_MODE];
    }
}
