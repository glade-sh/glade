@IsTest private class G5TaskVersion {
    @IsTest static void prefix() {
        System.assert(false, 'G5|' + String.valueOf(Task.WhatId.getDescribe().getReferenceTo()));
    }
    @IsTest static void full() {
        List<String> targets = new List<String>();
        for (Schema.SObjectType target : Task.WhatId.getDescribe().getReferenceTo()) {
            targets.add(String.valueOf(target));
        }
        System.assert(false, 'G5|' + String.join(targets, ','));
    }
    @IsTest static void dynamicToken() {
        Schema.SObjectField field = Task.SObjectType.getDescribe().fields.getMap().get('WhatId');
        System.assert(false, 'G5|' + String.valueOf(field.getDescribe().getReferenceTo()));
    }
    @IsTest static void namedHelper() {
        System.assert(false, 'G5|' + G5TaskHelperVersion.prefix());
    }
}
