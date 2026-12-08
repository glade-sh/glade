public without sharing class G2pModeSel {
    public static List<Contact> userMode(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match' WITH USER_MODE];
    }
    public static List<Contact> userModeDynamic(Id parentId) {
        return Database.query('SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = \'Probe Match\'', AccessLevel.USER_MODE);
    }
    public static List<Contact> systemMode(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match' WITH SYSTEM_MODE];
    }
}
