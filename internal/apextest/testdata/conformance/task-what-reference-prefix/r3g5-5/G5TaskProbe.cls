@IsTest private class G5TaskProbe {
    @IsTest static void full() {
        List<String> targets = new List<String>();
        for (Schema.SObjectType target : Task.WhatId.getDescribe().getReferenceTo()) {
            targets.add(String.valueOf(target));
        }
        System.assert(false, 'G5|' + String.join(targets, ','));
    }
}
