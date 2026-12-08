String soql = 'SELECT Id, (SELECT Id FROM CombinedAttachments), (SELECT Id FROM NotesAndAttachments) FROM JuniperView__c WHERE Id = :parentId';
Id parentId = parent.Id;

for (String route : new List<String>{'binds','locator'}) {
    try {
        SObject record;
        if (route == 'binds') {
            record = Database.queryWithBinds(soql, new Map<String,Object>{'parentId'=>parentId}, AccessLevel.SYSTEM_MODE)[0];
        } else {
            record = Database.getQueryLocator(soql).iterator().next();
        }
        // @REPORT_VIEWS@
    } catch (Exception e) {
        System.debug('G5=' + route + ':' + e.getTypeName() + ':' + e.getMessage());
    }
}
