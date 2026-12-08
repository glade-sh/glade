public inherited sharing class G2pInheritedSel {
    public static List<Contact> rows(Id parentId) {
        return [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match'];
    }
}
