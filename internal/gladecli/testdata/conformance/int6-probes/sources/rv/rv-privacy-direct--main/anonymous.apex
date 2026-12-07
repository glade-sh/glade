Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
for (String objectName : new List<String>{'Account', 'AFixtureMissingObject__c', 'PrivacyRTBFRequest'}) {
    Schema.SObjectType objectType = objects.get(objectName);
    System.debug(LoggingLevel.ERROR, 'INT6|privacy|' + 'direct' + '|' + objectName
        + '|contains=' + objects.containsKey(objectName) + '|lookup=' + (objectType != null));
}
