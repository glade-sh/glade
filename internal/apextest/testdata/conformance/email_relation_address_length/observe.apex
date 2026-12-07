Map<String,Object> observed = new Map<String,Object>();
List<String> recipients = new List<String>{'p000@example.invalid','p001@example.invalid','p002@example.invalid','p003@example.invalid','p004@example.invalid','p005@example.invalid','p006@example.invalid','p007@example.invalid','p008@example.invalid','p009@example.invalid','p010@example.invalid','p011@example.invalid','p012@example.invalid','p013@example.invalid','p014@example.invalid','p015@example.invalid'};
String longSingle = 'recipient@' + 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.' +
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.' +
    'ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc.' +
    'ddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
Map<String,String> addresses = new Map<String,String>{
    'control' => recipients[0],
    'shortSemi' => recipients[0] + ';' + recipients[1],
    'longSemi' => String.join(recipients, ';'),
    'longComma' => String.join(recipients, ','),
    'spacedList' => recipients[0] + '; ' + recipients[1] + ', ' + recipients[2],
    'exactSingle' => longSingle.substring(0,255),
    'longSingle' => longSingle,
    'longSecond' => recipients[0] + ';' + longSingle
};
for(String shape : new List<String>{'control','shortSemi','longSemi','longComma','spacedList','exactSingle','longSingle','longSecond'}) {
    String address = addresses.get(shape);
    EmailMessage message = new EmailMessage(Subject='Recipient bound', FromAddress='sender@example.invalid', ToAddress=address, Incoming=false, Status='3');
    Integer beforeMessages = [SELECT COUNT() FROM EmailMessage WHERE Subject = 'Recipient bound'];
    Integer beforeRelations = [SELECT COUNT() FROM EmailMessageRelation WHERE RelationType = 'ToAddress'];
    Database.SaveResult saved = Database.insert(message,false);
    Map<String,Object> row = new Map<String,Object>{'inputLength'=>address.length(),'saved'=>saved.isSuccess()};
    observed.put(shape,row);
    if(!saved.isSuccess()) {
        Database.Error error = saved.getErrors()[0];
        row.put('status',String.valueOf(error.getStatusCode()));
        row.put('fields',error.getFields());
        row.put('messageDelta',[SELECT COUNT() FROM EmailMessage WHERE Subject = 'Recipient bound'] - beforeMessages);
        row.put('relationDelta',[SELECT COUNT() FROM EmailMessageRelation WHERE RelationType = 'ToAddress'] - beforeRelations);
        continue;
    }
    Id messageId = saved.getId();
    List<String> relationAddresses = new List<String>();
    for(EmailMessageRelation relation : [SELECT RelationAddress FROM EmailMessageRelation WHERE EmailMessageId = :messageId AND RelationType = 'ToAddress']) {
        relationAddresses.add(relation.RelationAddress);
    }
    relationAddresses.sort();
    row.put('relations',relationAddresses);
}
