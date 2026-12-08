public class NRvWhatId59 { public static List<Boolean> inspect() {
List<Boolean> present = new List<Boolean>();
for (Schema.SObjectType activity : new List<Schema.SObjectType>{Task.SObjectType, Event.SObjectType}) {
    Boolean found = false;
    for (Schema.SObjectType target : activity.getDescribe().fields.getMap().get('WhatId').getDescribe().getReferenceTo()) {
        if (target.getDescribe().getName().equalsIgnoreCase('PrivacyRTBFRequest')) found = true;
    }
    present.add(found);
}
return present;
} }
