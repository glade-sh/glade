String groupName = 'HealthCloud';
String objectName = 'Account';
String api = '52.0';
Set<String> targets = new Set<String>{'SourceSystemIdentifier'};

String objects = 'callout:SelfOrg/services/data/v' + api + '/sobjects/';
Http http = new Http();
HttpRequest req = new HttpRequest();
req.setMethod('GET');
req.setEndpoint(objects + objectName + '/describe');
HttpResponse response = http.send(req);
Boolean checkInventory = response.getStatusCode() == 404;
if (checkInventory) {
    List<Object> errors = (List<Object>) JSON.deserializeUntyped(response.getBody());
    System.assertEquals('NOT_FOUND', (String) ((Map<String, Object>) errors[0]).get('errorCode'));
    req.setEndpoint(objects);
    response = http.send(req);
}
System.assertEquals(200, response.getStatusCode());

String listKey = checkInventory ? 'sobjects' : 'fields';
String describedObject;
Set<String> names = new Set<String>();
// Keep only names from large permission-object describes and object inventories.
JSONParser parser = JSON.createParser(response.getBody());
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
while (parser.nextToken() == JSONToken.FIELD_NAME) {
    String key = parser.getText();
    JSONToken value = parser.nextToken();
    if (key == 'name') {
        System.assertEquals(JSONToken.VALUE_STRING, value);
        describedObject = parser.getText();
    } else if (key == listKey) {
        System.assertEquals(JSONToken.START_ARRAY, value);
        while (parser.nextToken() != JSONToken.END_ARRAY) {
            System.assertEquals(JSONToken.START_OBJECT, parser.getCurrentToken());
            String entryName;
            while (parser.nextToken() == JSONToken.FIELD_NAME) {
                String entryKey = parser.getText();
                parser.nextToken();
                if (entryKey == 'name') {
                    System.assertEquals(JSONToken.VALUE_STRING, parser.getCurrentToken());
                    entryName = parser.getText();
                }
                parser.skipChildren();
            }
            System.assertEquals(JSONToken.END_OBJECT, parser.getCurrentToken());
            System.assert(String.isNotBlank(entryName), 'Unnamed entry');
            names.add(entryName);
        }
    } else {
        parser.skipChildren();
    }
}
System.assertEquals(JSONToken.END_OBJECT, parser.getCurrentToken());
System.assert(!names.isEmpty(), 'Empty or missing ' + listKey);
if (checkInventory) {
    System.assert(!names.contains(objectName), 'Object is listed but describe returned 404');
} else {
    System.assertEquals(objectName, describedObject);
}
for (String fieldName : targets) {
    Boolean present = !checkInventory && names.contains(fieldName);
    System.debug(JSON.serialize(new List<Object>{groupName, objectName, fieldName, api, present}));
}
