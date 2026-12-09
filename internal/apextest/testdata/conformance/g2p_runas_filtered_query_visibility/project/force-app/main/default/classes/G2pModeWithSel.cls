public with sharing class G2pModeWithSel {
    public static List<Contact> userMode(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match' WITH USER_MODE];
    }
    public static List<Contact> systemMode(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match' WITH SYSTEM_MODE];
    }
    public static List<Contact> systemModeDynamic(Id parentId) {
        return Database.query('SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = \'Probe Match\'', AccessLevel.SYSTEM_MODE);
    }
}
