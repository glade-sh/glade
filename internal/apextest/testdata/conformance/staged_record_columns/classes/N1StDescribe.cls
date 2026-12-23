@IsTest private class N1StDescribe {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Schema.SObjectType token = Schema.getGlobalDescribe().get(N1StH.T);
        Map<String, Schema.SObjectField> fields = token.getDescribe().fields.getMap();
        for (String n : new List<String>{'Name', 'Payload', 'SourceName'}) {
            Schema.DescribeFieldResult f = fields.get(n).getDescribe();
            N1StH.out.add('describe ' + f.getName() + ' label=' + f.getLabel() + ' soap=' + f.getSoapType() + ' bytes=' + f.getByteLength() + ' filter=' + f.isFilterable() + ' sort=' + f.isSortable() + ' group=' + f.isGroupable() + ' nameField=' + f.isNameField() + ' idLookup=' + f.isIdLookup() + ' html=' + f.isHtmlFormatted() + ' unique=' + f.isUnique() + ' case=' + f.isCaseSensitive() + ' access=' + f.isAccessible() + ' perm=' + f.isPermissionable() + ' ext=' + f.isExternalID() + ' calc=' + f.isCalculated());
        }

        N1StH.done();
    }
}
