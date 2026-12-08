Account record = new Account(Name='Example');
insert record;
Account withName = [SELECT Id, Name FROM Account WHERE Id = :record.Id];
Account withoutName = [SELECT Id FROM Account WHERE Id = :record.Id];
List<Account> projections = new List<Account>{withName, withoutName};
for (Integer i = 0; i < projections.size(); i++) {
    Account picked = projections[i];
    String projection = i == 0 ? 'withName' : 'withoutName';
    Schema.DescribeSObjectResult info = picked.getSObjectType().getDescribe();
    Map<String, Object> view = new Map<String, Object>{
        'objectName' => info.getName(), 'record' => picked
    };
    String output = JSON.serialize(view);
    Map<String, Object> parsed = (Map<String, Object>) JSON.deserializeUntyped(output);
    Map<String, Object> body = (Map<String, Object>) parsed.get('record');

    JSONGenerator generator = JSON.createGenerator(false);
    generator.writeStartObject();
    generator.writeStringField('objectName', info.getName());
    generator.writeObjectField('record', picked);
    generator.writeEndObject();

    String idValue = String.valueOf(record.Id);
    String literal = JSON.serialize(new Map<String, Object>{'objectName' => 'Account', 'record' => picked});
    String reverse = JSON.serialize(new Map<String, Object>{'record' => picked, 'objectName' => info.getName()});
    Map<String, Object> row = new Map<String, Object>{
        'objectName' => parsed.get('objectName'),
        'schemaField' => info.fields.getMap().get('Name').getDescribe().getName(),
        'sameId' => idValue == (String) body.get('Id'),
        'populatedName' => picked.getPopulatedFieldsAsMap().containsKey('Name'),
        'hasName' => body.containsKey('Name'),
        'name' => body.get('Name'),
        'repeat' => output.equals(JSON.serialize(view)),
        'raw' => output.replace(idValue, '<id>'),
        'direct' => JSON.serialize(picked).replace(idValue, '<id>'),
        'literal' => literal.replace(idValue, '<id>'),
        'reverse' => reverse.replace(idValue, '<id>'),
        'generator' => generator.getAsString().replace(idValue, '<id>')
    };
    System.debug('PROBE|' + projection + '|' + JSON.serialize(row));
}
