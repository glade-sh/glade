@IsTest public without sharing class EvergreenFactory {
    public static SObject createRow() {
        return Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
    }
}
