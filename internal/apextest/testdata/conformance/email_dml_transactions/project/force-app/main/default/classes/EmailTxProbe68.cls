public class EmailTxProbe68 {
    public static Map<String,Object> probe() {
        Contact good = new Contact(LastName='Recipient', Email='tx@example.invalid');
        Contact gone = new Contact(LastName='Deleted', Email='gone@example.invalid');
        insert new List<Contact>{good,gone};
        delete gone;
        Map<String,Object> obs = new Map<String,Object>();
        for (String shape : new List<String>{'valid','missing','deleted'}) {
            String sub = 'tx-'+shape;
            EmailMessage m = new EmailMessage(Subject=sub,FromAddress='from@example.invalid',ToAddress=good.Email,Status='3');
            List<String> values = new List<String>{String.valueOf(good.Id)};
            if (shape=='missing') values.add('003000000000001');
            if (shape=='deleted') values.add(String.valueOf(gone.Id));
            m.ToIds = values;
            Database.SaveResult s = Database.insert(m,false);
            List<EmailMessage> msgs = [SELECT Id FROM EmailMessage WHERE Subject=:sub];
            obs.put(shape,new List<Object>{s.isSuccess()?'OK':String.valueOf(s.getErrors()[0].getStatusCode()),msgs.size(),[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId IN :msgs AND RelationType='ToAddress']});
        }
        return obs;
    }

    public static String save(EmailMessage m) {
        Database.SaveResult s = Database.insert(m, false);
        return s.isSuccess() ? 'OK' : String.valueOf(s.getErrors()[0].getStatusCode());
    }

    public static Map<String,Object> versionMatrix(EmailMessage m) {
        return new Map<String,Object>{
            'from62' => EmailTxProbe62.cross(m.clone()), 'to62' => EmailTxProbe62.save(m.clone()),
            'from63' => EmailTxProbe63.cross(m.clone()), 'to63' => EmailTxProbe63.save(m.clone()),
            'from64' => EmailTxProbe64.cross(m.clone()), 'to64' => EmailTxProbe64.save(m.clone()),
            'from65' => EmailTxProbe65.cross(m.clone()), 'to65' => EmailTxProbe65.save(m.clone()),
            'from66' => EmailTxProbe66.cross(m.clone()), 'to66' => EmailTxProbe66.save(m.clone()),
            'from67' => EmailTxProbe67.cross(m.clone()), 'to67' => EmailTxProbe67.save(m.clone())
        };
    }

    public static Map<String,Object> shapes(Contact good, Contact other) {
        Map<String,Object> o=new Map<String,Object>();
        EmailMessage m=new EmailMessage(Subject='shape',ToAddress=good.Email,Status='3',FromAddress='from@example.invalid');
        m.ToIds=new String[]{String.valueOf(good.Id)};
        try { insert m; o.put('statement','OK'); } catch(DmlException e){o.put('statement',String.valueOf(e.getDmlStatusCode(0)));}
        try { Database.insert(m,true); o.put('singleAll','OK'); } catch(DmlException e){o.put('singleAll',String.valueOf(e.getDmlStatusCode(0)));}
        try { insert new List<EmailMessage>{m}; o.put('listStatement','OK'); } catch(DmlException e){o.put('listStatement',String.valueOf(e.getDmlStatusCode(0)));}
        try { Database.insert(new List<EmailMessage>{m},true); o.put('listAll','OK'); } catch(DmlException e){o.put('listAll',String.valueOf(e.getDmlStatusCode(0)));}
        try { upsert m; o.put('upsert','OK'); } catch(DmlException e){o.put('upsert',String.valueOf(e.getDmlStatusCode(0)));}
        Database.UpsertResult u=Database.upsert(m,false);o.put('partialUpsert',u.isSuccess()?'OK':String.valueOf(u.getErrors()[0].getStatusCode()));
        m.ToIds=new List<String>();o.put('empty',save(m));
        m.ToIds=new List<String>{String.valueOf(good.Id),String.valueOf(other.Id)};o.put('multi',save(m));
        for(String style :new List<String>{'ids','objects','null'}) {
            try {
                if(style=='ids')m.put('ToIds',new List<Id>{good.Id});
                else if(style=='objects')m.put('ToIds',new List<Object>{String.valueOf(good.Id)});
                else m.put('ToIds',null);
                o.put(style,save(m));
            } catch(Exception e) {o.put(style,e.getTypeName());}
        }
        m.ToIds=new String[]{String.valueOf(good.Id)};
        m.Subject='X'.leftPad(255,'X')+'XX';
        EmailMessage clean=new EmailMessage(Subject='clean',Status='3',ToAddress=good.Email);
        List<String> partial=new List<String>();
        for(Database.SaveResult r:Database.insert(new List<EmailMessage>{clean,m},false))partial.add(r.isSuccess()?'OK':String.valueOf(r.getErrors()[0].getStatusCode()));
        o.put('mixed',partial);
        return o;
        }
    public static String triggerResult;
}
