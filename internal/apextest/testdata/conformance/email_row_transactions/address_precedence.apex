Savepoint sp=Database.setSavepoint();
String addr='one@example.invalid', nameA='Person A <'+addr+'>', nameB='Person B <'+addr+'>';
String longAddr='recipient@' + 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.' +
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.' +
    'ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc.' +
    'ddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
List<String> output=new List<String>();
List<String> inputs=new List<String>{addr+';'+nameA,nameA+';'+addr,nameA+';'+nameB,nameB+';'+nameA};
for(Integer i=0;i<inputs.size();i++) {
    EmailMessage m=new EmailMessage(Subject='duplicate '+i,ToAddress=inputs[i],Status='3');
    Database.SaveResult saved=Database.insert(m,false);
    List<String> tags=new List<String>();
    for(EmailMessageRelation rel:[SELECT RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:m.Id AND RelationType='ToAddress']) {
        String s=rel.RelationAddress;
        tags.add(s==addr?'bare':(s==nameA?'firstName':(s==nameB?'secondName':'other')));
    }
    tags.sort();
    output.add('display'+i+'='+String.join(tags,'+'));
}
List<EmailMessage> mixed=new List<EmailMessage>{new EmailMessage(Subject='bad and long',ToAddress=longAddr+';bad',Status='3'),new EmailMessage(Subject='valid control',ToAddress=addr,Status='3')};
for(Database.SaveResult r:Database.insert(mixed,false)) output.add('mixed='+(r.isSuccess()?'ok':String.valueOf(r.getErrors()[0].getStatusCode())));
for(String role:new String[]{'FromAddress','ToAddress','CcAddress','BccAddress'}) {
    EmailMessage m=new EmailMessage(Subject=role,Status='3');
    m.put(role,'bad');
    Database.SaveResult r=Database.insert(m,false);
    if(!r.isSuccess()) output.add(role+'='+r.getErrors()[0].getMessage());
}
System.debug('CHECK|' + String.join(output,'~'));
Database.rollback(sp);
