public without sharing class G2pWithoutCaller {
    public static List<Contact> rows(Id parentId) {
        return G2pInheritedSel.rows(parentId);
    }
    public static List<Contact> direct(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match'];
    }
}
