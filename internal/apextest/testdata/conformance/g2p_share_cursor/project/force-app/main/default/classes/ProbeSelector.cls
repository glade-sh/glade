public with sharing class ProbeSelector {
    public static Map<String,Object> observe(Id parentId, Id childId, Id otherParentId) {
        Map<String,Object> row = new Map<String,Object>();
        row.put('canRead', Account.SObjectType.getDescribe().isAccessible()
            && Contact.SObjectType.getDescribe().isAccessible()
            && Contact.Id.getDescribe().isAccessible()
            && Contact.AccountId.getDescribe().isAccessible()
            && Contact.LastName.getDescribe().isAccessible());
        List<Contact> children = [
            SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Probe Match'
        ];
        row.put('exact', children.size());
        row.put('rightChild', children.size() == 1 && children[0].Id == childId);
        row.put('parentVisible', [SELECT Id FROM Account WHERE Id = :parentId].size());
        List<Contact> byId = [SELECT AccountId, LastName FROM Contact WHERE Id = :childId];
        row.put('byId', byId.size());
        if (!byId.isEmpty()) {
            row.put('parentMatches', byId[0].AccountId == parentId);
            row.put('nameMatches', 'Probe Match'.equals(byId[0].LastName));
        }
        row.put('parentOnly', [SELECT Id FROM Contact WHERE AccountId = :parentId].size());
        row.put('wrongName', [SELECT Id FROM Contact WHERE AccountId = :parentId AND LastName = 'Absent'].size());
        row.put('otherParent', [SELECT Id FROM Contact WHERE AccountId = :otherParentId AND LastName = 'Probe Match'].size());
        return row;
    }
}
