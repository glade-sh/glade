@isTest
private class EmailRowTransactionProbe {
    @isTest static void observe() {
        String salt = EncodingUtil.convertToHex(Crypto.generateAESKey(128)).substring(0,8);
        Contact good = new Contact(LastName='Tx Good ' + salt,Email=salt+'good@example.invalid');
        Contact gone = new Contact(LastName='Tx Gone ' + salt,Email=salt+'gone@example.invalid');
        insert new List<Contact>{good,gone};
        delete gone;
        Case parent = new Case(Subject='Email Tx',Origin='Web',Status='New');
        insert parent;
        String fromAddress = 'sender@example.invalid';
        List<String> observations = new List<String>();
        for (String shape : new List<String>{'missing','deleted'}) {
            String invalidId = shape == 'missing' ? '003000000000001' : String.valueOf(gone.Id);
            EmailMessage msg = new EmailMessage(Subject=shape,ParentId=parent.Id,FromAddress=fromAddress,
                ToAddress=good.Email,ToIds=new String[]{String.valueOf(good.Id),invalidId},Status='3');
            Integer before = [SELECT COUNT() FROM EmailMessageRelation];
            Database.SaveResult saved = Database.insert(msg,false);
            String outcome = saved.isSuccess() ? 'ok' : String.valueOf(saved.getErrors()[0].getStatusCode());
            List<EmailMessageRelation> links = [SELECT RelationType,RelationId FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id];
            List<String> roles = new List<String>();
            for (EmailMessageRelation link : links) roles.add(link.RelationType + (link.RelationId==good.Id ? '-good' : (link.RelationId==null ? '-null' : '-other')));
            roles.sort();
            observations.add(shape+'='+outcome+'/'+[SELECT COUNT() FROM EmailMessage WHERE ParentId=:parent.Id AND Subject=:shape]+'/'+([SELECT COUNT() FROM EmailMessageRelation]-before)+'/'+String.join(roles,'+'));
        }
        String longAddress = 'recipient@' + 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.' +
            'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.' +
            'ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc.' +
            'ddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
        for (String shape : new List<String>{'addressed','blankFirst','blankLast','noParent'}) {
            List<EmailMessage> batch = new List<EmailMessage>();
            List<String> subjects = new List<String>();
            Integer before = [SELECT COUNT() FROM EmailMessageRelation];
            for (Integer i=0; i<3; i++) {
                String subject = salt+shape+i;
                subjects.add(subject);
                String address = i==1 ? 'prefix@example.invalid;'+longAddress : 'two@example.invalid';
                if ((i==0 && shape=='blankFirst') || (i==2 && shape=='blankLast')) address=null;
                batch.add(new EmailMessage(Subject=subject,FromAddress=fromAddress,Status='3',
                    ParentId=shape=='noParent' ? null : parent.Id,ToAddress=address));
            }
            Database.SaveResult[] saved = Database.insert(batch,false);
            Set<String> storedSubjects = new Set<String>();
            for (EmailMessage msg : [SELECT Subject FROM EmailMessage WHERE Subject IN :subjects]) storedSubjects.add(msg.Subject);
            List<String> rows = new List<String>();
            for(Integer i=0;i<3;i++) rows.add((saved[i].isSuccess()?'ok':String.valueOf(saved[i].getErrors()[0].getStatusCode())) + (storedSubjects.contains(subjects[i]) ? '-1':'-0'));
            observations.add(shape+'='+String.join(rows,'+')+'/'+([SELECT COUNT() FROM EmailMessageRelation]-before));
        }
        List<String> addresses = new List<String>{null,'','   ',';, ,;','first@example.invalid; second@example.invalid,third@example.invalid'};
        for(Integer i=0;i<addresses.size();i++) {
            EmailMessage msg = new EmailMessage(Subject='delimiter'+i,FromAddress=fromAddress,ToAddress=addresses[i],Status='3');
            Database.SaveResult saved=Database.insert(msg,false);
            List<String> pairs=new List<String>();
            if(saved.isSuccess()) {
                for(EmailMessageRelation row : [SELECT RelationType,RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id]) {
                    String addr = row.RelationAddress;
                    String tag = addr==null?'null':(addr==fromAddress?'sender':(addr=='first@example.invalid'?'first':(addr=='second@example.invalid'?'second':(addr=='third@example.invalid'?'third':'other'))));
                    pairs.add(row.RelationType+'-'+tag);
                }
                pairs.sort();
            }
            observations.add('delimiter'+i+'='+(saved.isSuccess()?'ok':String.valueOf(saved.getErrors()[0].getStatusCode()))+'/'+String.join(pairs,'+'));
        }
        String sharedAddress = salt+'shared@example.invalid';
        List<EmailMessage> retry = new List<EmailMessage>{
            new EmailMessage(Subject='first',ParentId=parent.Id,FromAddress=fromAddress,ToAddress=sharedAddress,Status='3'),
            new EmailMessage(Subject='second',ParentId=parent.Id,FromAddress=fromAddress,ToAddress=sharedAddress,Status='3')
        };
        Database.SaveResult[] savedRetry = Database.insert(retry,false);
        observations.add('retry='+savedRetry[0].isSuccess()+'+'+savedRetry[1].isSuccess());
        if (savedRetry[0].isSuccess() && savedRetry[1].isSuccess()) {
            Contact shared=new Contact(LastName='Tx Shared '+salt,Email=sharedAddress);
            insert shared;
            Id secondId=savedRetry[1].getId();
            Id firstId=savedRetry[0].getId();
            Database.SaveResult linked=Database.insert(new EmailMessageRelation(EmailMessageId=secondId,RelationType='ToAddress',RelationId=shared.Id),false);
            observations.add('link='+linked.isSuccess()+'/'+[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId=:firstId AND RelationId=:shared.Id]+'/'+[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId=:secondId AND RelationId=:shared.Id]);
        }
        System.assert(false, 'OBS|' + JSON.serialize(observations));
    }
}
