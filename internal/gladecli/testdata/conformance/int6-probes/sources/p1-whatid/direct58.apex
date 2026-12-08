Integer activityCountBefore = [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event];
List<Boolean> present = new List<Boolean>();
for (Schema.SObjectType activity : new List<Schema.SObjectType>{Task.SObjectType, Event.SObjectType}) {
    Boolean found = false;
    for (Schema.SObjectType target : activity.getDescribe().fields.getMap().get('WhatId').getDescribe().getReferenceTo()) {
        if (target.getDescribe().getName().equalsIgnoreCase('PrivacyRTBFRequest')) found = true;
    }
    present.add(found);
}
System.debug(LoggingLevel.ERROR, 'INT6|whatid|' + JSON.serialize(present));
System.assertEquals({residue}, [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event] - activityCountBefore, 'Task and Event row-count delta');
