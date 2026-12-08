@IsTest private class G5TaskVectorProbe {
    @IsTest static void compareEntireOrder() {
        List<Schema.SObjectType> direct = Task.WhatId.getDescribe().getReferenceTo();
        Schema.SObjectField field = Task.SObjectType.getDescribe().fields.getMap().get('WhatId');
        List<Schema.SObjectType> byName = field.getDescribe().getReferenceTo();
        List<Schema.SObjectType> byHelper = G5TaskVectorHelperProbe.references();
        System.assert(false, 'G5|dynamicSame=' + (names(direct) == names(byName))
            + ',helperSame=' + (names(direct) == names(byHelper)) + ',direct=' + names(direct));
    }

    static String names(List<Schema.SObjectType> targets) {
        List<String> values = new List<String>();
        for (Schema.SObjectType target : targets) values.add(String.valueOf(target));
        return String.join(values, ',');
    }
}
