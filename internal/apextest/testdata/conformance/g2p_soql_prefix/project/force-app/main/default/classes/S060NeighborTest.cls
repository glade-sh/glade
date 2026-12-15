@IsTest private class S060NeighborTest {
    @IsTest static void allowedOffset() {
        S060Prefix.seed('JX', false);
        for (Integer amount : new List<Integer>{2,9}) {
            for (String order : new List<String>{'default','id','field'}) {
                String sortClause = order=='default' ? '' : (order=='id' ? ' ORDER BY Id' : ' ORDER BY LastName DESC, Id');
                String q='SELECT Id,(SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\''+sortClause+' LIMIT 3 OFFSET '+amount+') FROM Account WHERE Id=:parent LIMIT 1';
                S060Prefix.observe('offset'+amount+'/'+order,q,'Contacts',false);
            }
        }
        System.assert(false, 'OUT:'+JSON.serialize(S060Prefix.results));
    }
    @IsTest static void customChildren() {
        PermissionSet permission = [SELECT Id FROM PermissionSet WHERE Name='S060LookupAccess'];
        System.runAs(new User(Id=UserInfo.getUserId())) {
            insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=permission.Id);
        }
        S060Prefix.seed('JX', false);
        Id target = S060Prefix.parent;
        S060LookupSeed.connect(target);
        for (String prefix : new List<String>{'JX','JY'}) {
            for (String order : new List<String>{'default','id','field'}) {
                String sortClause = order=='default' ? '' : (order=='id' ? ' ORDER BY Id' : ' ORDER BY LastName DESC, Id');
                String q='SELECT Id,(SELECT Id, LastName FROM S060People__r WHERE LastName LIKE \''+prefix+'%\''+sortClause+') FROM Account WHERE Id=:parent';
                S060Prefix.observe(prefix+'/'+order,q,'S060People__r',false);
            }
        }
        System.assert(false, 'OUT:'+JSON.serialize(S060Prefix.results));
    }
}
