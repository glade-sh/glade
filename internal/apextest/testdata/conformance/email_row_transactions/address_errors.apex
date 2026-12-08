Savepoint outerSavepoint = Database.setSavepoint();
String address = 'one@example.invalid';
String longAddress = 'recipient@' + 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.' +
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.' +
    'ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc.' +
    'ddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
List<String> answers = new List<String>();
for (String shape : new List<String>{'display','quotedDisplay','displayComma','angle','spacedAt','unqualified','plusTag','duplicateDisplay','badBeforeLong','longBeforeBad','badCcLongTo','badFromLongTo','longCc','longBcc','longFrom'}) {
    EmailMessage msg = new EmailMessage(Subject=shape,Status='3');
    if (shape=='display') msg.ToAddress='Jane Doe <'+address+'>';
    if (shape=='quotedDisplay') msg.ToAddress='"Jane Doe" <'+address+'>';
    if (shape=='displayComma') msg.ToAddress='"Doe, Jane" <'+address+'>';
    if (shape=='angle') msg.ToAddress='<'+address+'>';
    if (shape=='spacedAt') msg.ToAddress='one @example.invalid';
    if (shape=='unqualified') msg.ToAddress='one@internal';
    if (shape=='plusTag') msg.ToAddress='one+tag@example.invalid';
    if (shape=='duplicateDisplay') msg.ToAddress=address+';Jane Doe <'+address+'>';
    if (shape=='badBeforeLong') msg.ToAddress='bad;'+longAddress;
    if (shape=='longBeforeBad') msg.ToAddress=longAddress+';bad';
    if (shape=='badCcLongTo') {msg.CcAddress='bad';msg.ToAddress=longAddress;}
    if (shape=='badFromLongTo') {msg.FromAddress='bad';msg.ToAddress=longAddress;}
    if (shape=='longCc') msg.CcAddress=longAddress;
    if (shape=='longBcc') msg.BccAddress=longAddress;
    if (shape=='longFrom') msg.FromAddress=longAddress;
    Database.SaveResult saved=Database.insert(msg,false);
    List<String> details=new List<String>();
    if (saved.isSuccess()) {
        for (EmailMessageRelation rel:[SELECT RelationAddress,RelationType FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id]) {
            String a=rel.RelationAddress;
            details.add(rel.RelationType+'-'+(a==address?'normalized':(a==msg.ToAddress?'input':'other')));
        }
    } else details.addAll(saved.getErrors()[0].getFields());
    details.sort();
    answers.add(shape+'='+(saved.isSuccess()?'ok':String.valueOf(saved.getErrors()[0].getStatusCode()))+'/'+String.join(details,'+'));
}
List<List<String>> lists = new List<List<String>>{
    new List<String>{'bad',longAddress,address},new List<String>{longAddress,'bad',address},new List<String>{'bad',address,address}
};
for(Integer i=0;i<lists.size();i++) {
    List<EmailMessage> msgs=new List<EmailMessage>();
    List<String> subjects=new List<String>();
    for (Integer j=0;j<3;j++) {String s='mixed-'+i+'-'+j; subjects.add(s); msgs.add(new EmailMessage(Subject=s,ToAddress=lists[i][j],Status='3'));}
    Database.SaveResult[] results=Database.insert(msgs,false);
    Set<String> storedSubjects=new Set<String>();
    for(EmailMessage saved:[SELECT Subject FROM EmailMessage WHERE Subject IN :subjects]) storedSubjects.add(saved.Subject);
    List<String> rows=new List<String>();
    for(Integer j=0;j<3;j++) rows.add((results[j].isSuccess()?'ok':String.valueOf(results[j].getErrors()[0].getStatusCode()))+(storedSubjects.contains(subjects[j])?'-1':'-0'));
    answers.add('mixed'+i+'='+String.join(rows,'+'));
}
Savepoint innerSavepoint = Database.setSavepoint();
EmailMessage first=new EmailMessage(Subject='reuse',ToAddress=address,Status='3');
insert first;
Id oldMessage=first.Id;
Id oldRelation=[SELECT Id FROM EmailMessageRelation WHERE EmailMessageId=:oldMessage AND RelationType='ToAddress'].Id;
Database.rollback(innerSavepoint);
EmailMessage second=new EmailMessage(Subject='reuse',ToAddress=address,Status='3');
insert second;
Id newRelation=[SELECT Id FROM EmailMessageRelation WHERE EmailMessageId=:second.Id AND RelationType='ToAddress'].Id;
answers.add('explicitRollback='+(oldMessage==second.Id)+'/'+(oldRelation==newRelation));
System.debug('EDGE|' + String.join(answers,','));
Database.rollback(outerSavepoint);
