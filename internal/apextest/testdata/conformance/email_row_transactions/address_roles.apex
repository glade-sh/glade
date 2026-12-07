Savepoint sp = Database.setSavepoint();
String firstAddress = 'one@example.invalid';
String secondAddress = 'two@example.invalid';
List<String> answers = new List<String>();
for (String shape : new List<String>{'none','ccOnly','bccOnly','fromOnly','allSame','repeated','repeatCase','upperFirst','upperOnly','repeatRole','spaced','listFrom','invalidTo','invalidCc'}) {
    EmailMessage msg = new EmailMessage(Subject='address roles',Status='3');
    if (shape=='fromOnly' || shape=='allSame' || shape=='repeatRole') msg.FromAddress=firstAddress;
    if (shape=='listFrom') msg.FromAddress=firstAddress+';'+secondAddress;
    if (shape=='ccOnly' || shape=='allSame') msg.CcAddress=firstAddress;
    if (shape=='bccOnly' || shape=='allSame') msg.BccAddress=firstAddress;
    if (shape=='allSame') msg.ToAddress=firstAddress;
    if (shape=='repeated') msg.ToAddress=firstAddress+';'+firstAddress;
    if (shape=='repeatCase') msg.ToAddress=firstAddress+';'+firstAddress.toUpperCase();
    if (shape=='upperFirst') msg.ToAddress=firstAddress.toUpperCase()+';'+firstAddress;
    if (shape=='upperOnly') msg.ToAddress=firstAddress.toUpperCase();
    if (shape=='repeatRole') {
        msg.CcAddress=firstAddress+';'+secondAddress;
        msg.BccAddress=firstAddress+','+secondAddress;
        msg.ToAddress=firstAddress+';'+secondAddress;
    }
    if (shape=='spaced') msg.ToAddress=' ; '+firstAddress+' ,, ; '+secondAddress+' ; ';
    if (shape=='invalidTo') msg.ToAddress='bad';
    if (shape=='invalidCc') msg.CcAddress='bad';
    Database.SaveResult saved=Database.insert(msg,false);
    List<String> pairs = new List<String>();
    if (saved.isSuccess()) {
        for (EmailMessageRelation r : [SELECT RelationType,RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id]) {
            String a=r.RelationAddress;
            String tag=a==null?'null':(a.equals(firstAddress)?'one':(a.equals(firstAddress.toUpperCase())?'upper':(a.equals(secondAddress)?'two':(a=='bad'?'bad':'other'))));
            pairs.add(r.RelationType+'-'+tag);
        }
        pairs.sort();
    }
    answers.add(shape+'='+(saved.isSuccess()?'ok':String.valueOf(saved.getErrors()[0].getStatusCode()))+'/'+String.join(pairs,'+'));
}
System.debug('ROLE|' + String.join(answers,','));
Database.rollback(sp);
