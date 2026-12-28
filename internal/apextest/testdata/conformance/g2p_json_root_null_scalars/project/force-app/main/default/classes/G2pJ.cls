public class G2pJ {

    public static String send(String label, List<String> to, Id target, String opts, Boolean allOrNone) {
        try {
            Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
            m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
            if (to != null || label.contains('nulllist')) { m.setToAddresses(to); }
            if (target != null) { m.setTargetObjectId(target); }
            for (String op : opts.split(',')) {
                if (op == 'noact') { m.setSaveAsActivity(false); }
                if (op == 'act') { m.setSaveAsActivity(true); }
                if (op == 'nosig') { m.setUseSignature(false); }
                if (op == 'bcc') { m.setBccSender(true); }
                if (op == 'notreat') { m.setTreatTargetObjectAsRecipient(false); }
                if (op == 'treat') { m.setTreatTargetObjectAsRecipient(true); }
                if (op == 'sender') { m.setSenderDisplayName('Synthetic'); }
                if (op == 'reply') { m.setReplyTo('synthetic@example.invalid'); }
                if (op == 'cc') { m.setCcAddresses(new String[]{'synthetic-cc@example.invalid'}); }
            }
            Messaging.SendEmailResult[] r = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, allOrNone);
            String s = label + '|ok=' + r[0].isSuccess() + '|json=' + JSON.serialize(r);
            for (Messaging.SendEmailError er : r[0].getErrors()) { s += '|err=' + er.getStatusCode() + '/' + er.getMessage() + '/' + er.getFields() + '/' + er.getTargetObjectId(); }
            return s + '\n';
        } catch (Exception e) { return label + '|EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
    }
    public static String out = '';

    static String ser(String label, Object v, Integer mode) {
        try {
            String t = mode == 0 ? JSON.serialize(v) : mode == 1 ? JSON.serializePretty(v) : mode == 2 ? JSON.serialize(v, true) : JSON.serializePretty(v, true);
            return label + '=' + t + '\n';
        } catch (Exception e) { return label + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
    }
    static String g_j1() {
        String o = '';
try{Object x=JSON.deserialize('null', Date.class); o+='dn.des=OK '+x+'\n';}catch(Exception e){o+='dn.des=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Date.class); o+='dn.str=OK '+x+'\n';}catch(Exception e){o+='dn.str=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"null"', Date.class); o+='dn.quoted=OK '+x+'\n';}catch(Exception e){o+='dn.quoted=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"null"', Date.class); o+='dn.quotedstr=OK '+x+'\n';}catch(Exception e){o+='dn.quotedstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"2026-11-03"', Date.class); o+='dn.valid=OK '+x+'\n';}catch(Exception e){o+='dn.valid=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"2026-11-03"', Date.class); o+='dn.validstr=OK '+x+'\n';}catch(Exception e){o+='dn.validstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Datetime.class); o+='dn.dt=OK '+x+'\n';}catch(Exception e){o+='dn.dt=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Datetime.class); o+='dn.dtstr=OK '+x+'\n';}catch(Exception e){o+='dn.dtstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Integer.class); o+='dn.int=OK '+x+'\n';}catch(Exception e){o+='dn.int=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', String.class); o+='dn.string=OK '+x+'\n';}catch(Exception e){o+='dn.string=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Time.class); o+='dn.time=OK '+x+'\n';}catch(Exception e){o+='dn.time=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' null ', Date.class); o+='dn.ws=OK '+x+'\n';}catch(Exception e){o+='dn.ws=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\nnull', Date.class); o+='dn.nl=OK '+x+'\n';}catch(Exception e){o+='dn.nl=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[null]', List<Date>.class); o+='dn.list=OK '+x+'\n';}catch(Exception e){o+='dn.list=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('{"k":null}', Map<String,Date>.class); o+='dn.map=OK '+x+'\n';}catch(Exception e){o+='dn.map=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Contact c=(Contact)JSON.deserialize('{"Birthdate":null}', Contact.class); o+='dn.contact=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='dn.contact=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j2() {
        String o = '';
try{Object x=JSON.deserialize('[1]', Address.class); o+='ad.arr.d=OK '+x+'\n';}catch(Exception e){o+='ad.arr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[1]', Address.class); o+='ad.arr.s=OK '+x+'\n';}catch(Exception e){o+='ad.arr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"s"', Address.class); o+='ad.str.d=OK '+x+'\n';}catch(Exception e){o+='ad.str.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"s"', Address.class); o+='ad.str.s=OK '+x+'\n';}catch(Exception e){o+='ad.str.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('1', Address.class); o+='ad.num.d=OK '+x+'\n';}catch(Exception e){o+='ad.num.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('1', Address.class); o+='ad.num.s=OK '+x+'\n';}catch(Exception e){o+='ad.num.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('true', Address.class); o+='ad.true.d=OK '+x+'\n';}catch(Exception e){o+='ad.true.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('true', Address.class); o+='ad.true.s=OK '+x+'\n';}catch(Exception e){o+='ad.true.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Address.class); o+='ad.null.d=OK '+x+'\n';}catch(Exception e){o+='ad.null.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Address.class); o+='ad.null.s=OK '+x+'\n';}catch(Exception e){o+='ad.null.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('{"city":"A"}', Address.class); o+='ad.objok.d=OK '+x+'\n';}catch(Exception e){o+='ad.objok.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('{"city":"A"}', Address.class); o+='ad.objok.s=OK '+x+'\n';}catch(Exception e){o+='ad.objok.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[]', Address.class); o+='ad.emptyarr.d=OK '+x+'\n';}catch(Exception e){o+='ad.emptyarr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[]', Address.class); o+='ad.emptyarr.s=OK '+x+'\n';}catch(Exception e){o+='ad.emptyarr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[[1]]', Address.class); o+='ad.nested.d=OK '+x+'\n';}catch(Exception e){o+='ad.nested.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[[1]]', Address.class); o+='ad.nested.s=OK '+x+'\n';}catch(Exception e){o+='ad.nested.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' [1]', Address.class); o+='ad.sp.d=OK '+x+'\n';}catch(Exception e){o+='ad.sp.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict(' [1]', Address.class); o+='ad.sp.s=OK '+x+'\n';}catch(Exception e){o+='ad.sp.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\t[1]', Address.class); o+='ad.tab.d=OK '+x+'\n';}catch(Exception e){o+='ad.tab.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\t[1]', Address.class); o+='ad.tab.s=OK '+x+'\n';}catch(Exception e){o+='ad.tab.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n[1]', Address.class); o+='ad.lf.d=OK '+x+'\n';}catch(Exception e){o+='ad.lf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n[1]', Address.class); o+='ad.lf.s=OK '+x+'\n';}catch(Exception e){o+='ad.lf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\r[1]', Address.class); o+='ad.cr.d=OK '+x+'\n';}catch(Exception e){o+='ad.cr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\r[1]', Address.class); o+='ad.cr.s=OK '+x+'\n';}catch(Exception e){o+='ad.cr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\r\n[1]', Address.class); o+='ad.crlf.d=OK '+x+'\n';}catch(Exception e){o+='ad.crlf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\r\n[1]', Address.class); o+='ad.crlf.s=OK '+x+'\n';}catch(Exception e){o+='ad.crlf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('  \n  [1]', Address.class); o+='ad.sp2lf.d=OK '+x+'\n';}catch(Exception e){o+='ad.sp2lf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('  \n  [1]', Address.class); o+='ad.sp2lf.s=OK '+x+'\n';}catch(Exception e){o+='ad.sp2lf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n\n[1]', Address.class); o+='ad.lflf.d=OK '+x+'\n';}catch(Exception e){o+='ad.lflf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n\n[1]', Address.class); o+='ad.lflf.s=OK '+x+'\n';}catch(Exception e){o+='ad.lflf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n"s"', Address.class); o+='ad.lfstr.d=OK '+x+'\n';}catch(Exception e){o+='ad.lfstr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n"s"', Address.class); o+='ad.lfstr.s=OK '+x+'\n';}catch(Exception e){o+='ad.lfstr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' "s"', Address.class); o+='ad.spstr.d=OK '+x+'\n';}catch(Exception e){o+='ad.spstr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict(' "s"', Address.class); o+='ad.spstr.s=OK '+x+'\n';}catch(Exception e){o+='ad.spstr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\t1', Address.class); o+='ad.tabnum.d=OK '+x+'\n';}catch(Exception e){o+='ad.tabnum.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\t1', Address.class); o+='ad.tabnum.s=OK '+x+'\n';}catch(Exception e){o+='ad.tabnum.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_e4() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());

        Messaging.SingleEmailMessage[] ms = new Messaging.SingleEmailMessage[]{};
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'g2p-invalid-address'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{null}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'003000000000000AAA'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'bad1','bad2'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'005000000000000AAA'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{String.valueOf(cN.Id)}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{String.valueOf(aA.Id)}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{String.valueOf(lN.Id)}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{uid}); ms.add(m); }

        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setCcAddresses(new String[]{'g2p-bad-cc'}); m.setToAddresses(new String[]{'g2p-bad-to'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'g2p-invalid-address'}); ms.add(m); }
        Messaging.SendEmailResult[] r = null;
        try { r = Messaging.sendEmail(ms, false); o += 'e4.count=' + r.size() + '\n'; } catch (Exception e) { o += 'e4.EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
        if (r != null) {
            o += ser('e4.all', r, 0);
            o += ser('e4.allPretty', r, 1);
            o += ser('e4.allSuppress', r, 2);
            o += ser('e4.allPrettySuppress', r, 3);
            for (Integer i = 0; i < r.size(); i++) {
                o += 'e4.' + i + '.ok=' + r[i].isSuccess() + '\n';
                o += ser('e4.' + i + '.res', r[i], 0);
                o += ser('e4.' + i + '.resSuppress', r[i], 2);
                o += ser('e4.' + i + '.errors', r[i].getErrors(), 0);
                o += ser('e4.' + i + '.errorsPretty', r[i].getErrors(), 1);
                o += ser('e4.' + i + '.errorsSuppress', r[i].getErrors(), 2);
                for (Messaging.SendEmailError er : r[i].getErrors()) {
                    o += 'e4.' + i + '.err=' + er.getStatusCode() + '|' + er.getMessage() + '|' + er.getFields() + '|' + er.getTargetObjectId() + '\n';
                    o += ser('e4.' + i + '.errJson', er, 0);
                    o += ser('e4.' + i + '.errPretty', er, 1);
                    o += ser('e4.' + i + '.errSuppress', er, 2);
                    try { Map<String,Object> um = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(er)); o += 'e4.' + i + '.errKeys=' + um.keySet() + '\n'; } catch (Exception e) { o += 'e4.' + i + '.errKeys=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }
        try { Messaging.SendEmailResult[] r2 = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{ms[0]}, true); o += ser('e4.aon', r2, 0); } catch (Exception e) { o += 'e4.aon.EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }

        return o;
    }
    static String g_e4a() {
        String o = '';

        Messaging.SingleEmailMessage[] ms = new Messaging.SingleEmailMessage[]{};
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'g2p-invalid-address'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{null}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'003000000000000AAA'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'bad1','bad2'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'005000000000000AAA'}); ms.add(m); }

        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); m.setCcAddresses(new String[]{'g2p-bad-cc'}); m.setToAddresses(new String[]{'g2p-bad-to'}); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic'); ms.add(m); }
        { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setPlainTextBody('Synthetic'); m.setToAddresses(new String[]{'g2p-invalid-address'}); ms.add(m); }
        Messaging.SendEmailResult[] r = null;
        try { r = Messaging.sendEmail(ms, false); o += 'e4.count=' + r.size() + '\n'; } catch (Exception e) { o += 'e4.EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
        if (r != null) {
            o += ser('e4.all', r, 0);
            o += ser('e4.allPretty', r, 1);
            o += ser('e4.allSuppress', r, 2);
            o += ser('e4.allPrettySuppress', r, 3);
            for (Integer i = 0; i < r.size(); i++) {
                o += 'e4.' + i + '.ok=' + r[i].isSuccess() + '\n';
                o += ser('e4.' + i + '.res', r[i], 0);
                o += ser('e4.' + i + '.resSuppress', r[i], 2);
                o += ser('e4.' + i + '.errors', r[i].getErrors(), 0);
                o += ser('e4.' + i + '.errorsPretty', r[i].getErrors(), 1);
                o += ser('e4.' + i + '.errorsSuppress', r[i].getErrors(), 2);
                for (Messaging.SendEmailError er : r[i].getErrors()) {
                    o += 'e4.' + i + '.err=' + er.getStatusCode() + '|' + er.getMessage() + '|' + er.getFields() + '|' + er.getTargetObjectId() + '\n';
                    o += ser('e4.' + i + '.errJson', er, 0);
                    o += ser('e4.' + i + '.errPretty', er, 1);
                    o += ser('e4.' + i + '.errSuppress', er, 2);
                    try { Map<String,Object> um = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(er)); o += 'e4.' + i + '.errKeys=' + um.keySet() + '\n'; } catch (Exception e) { o += 'e4.' + i + '.errKeys=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }
        try { Messaging.SendEmailResult[] r2 = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{ms[0]}, true); o += ser('e4.aon', r2, 0); } catch (Exception e) { o += 'e4.aon.EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }

        return o;
    }
    static String g_j3a() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"attributes":{"type":"User"},"FirstName":"Ada"}}', Case.class); o+='ow.Case.u-first2.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-first2.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-first2.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-first2.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"attributes":{"type":"User"},"FirstName":"Ada"}}', Case.class); o+='ow.Case.u-first2.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-first2.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-first2.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-first2.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"attributes":{"type":"User"},"FirstName":"Ada"}}', Task.class); o+='ow.Task.u-first2.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-first2.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-first2.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-first2.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j3b() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-name-extra.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-name-extra.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-name-extra.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-name-extra.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-name-extra.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-name-extra.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-name-extra.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-name-extra.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-name-extra.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-name-extra.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-name-extra.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-name-extra.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}', Case.class); o+='ow.Case.a-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.a-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.a-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.a-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}', Case.class); o+='ow.Case.a-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.a-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.a-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.a-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}', Task.class); o+='ow.Task.a-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.a-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.a-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.a-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j3c() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Queue"}}}', Case.class); o+='ow.Case.q-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.q-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.q-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.q-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","attributes":{"type":"Queue"}}}', Case.class); o+='ow.Case.q-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.q-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.q-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.q-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Queue"}}}', Task.class); o+='ow.Task.q-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.q-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.q-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.q-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"FirstName":"Ada"}}', Case.class); o+='ow.Case.none-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.none-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.none-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.none-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada"}}', Case.class); o+='ow.Case.none-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.none-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.none-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.none-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"FirstName":"Ada"}}', Task.class); o+='ow.Task.none-first.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.none-first.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.none-first.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.none-first.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserializeStrict('{"Owner":{"FirstName":"Ada"}}', Task.class); o+='ow.Task.none-first.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.none-first.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.none-first.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.none-first.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic"}}', Case.class); o+='ow.Case.none-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.none-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.none-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.none-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic"}}', Case.class); o+='ow.Case.none-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.none-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.none-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.none-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic"}}', Task.class); o+='ow.Task.none-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.none-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.none-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.none-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j3d() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-bogus.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-bogus.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-bogus.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-bogus.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-bogus.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-bogus.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-bogus.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-bogus.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-bogus.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-bogus.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-bogus.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-bogus.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-bogus-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-bogus-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-bogus-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-bogus-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-bogus-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-bogus-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-bogus-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-bogus-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-bogus-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-bogus-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-bogus-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-bogus-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-name.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-name.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-name.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-name.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-name.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-name.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-name.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-name.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j3e() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"LastName":"Synthetic","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-last.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-last.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-last.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-last.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"LastName":"Synthetic","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-last.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-last.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-last.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-last.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"LastName":"Synthetic","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-last.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-last.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-last.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-last.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Username":"x@example.invalid","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-uname.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-uname.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-uname.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-uname.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Username":"x@example.invalid","attributes":{"type":"User"}}}', Case.class); o+='ow.Case.u-uname.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.u-uname.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.u-uname.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.u-uname.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Username":"x@example.invalid","attributes":{"type":"User"}}}', Task.class); o+='ow.Task.u-uname.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.u-uname.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.u-uname.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.u-uname.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserialize('{"Owner":{"Bogus":"x","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-bogus.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-bogus.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-bogus.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-bogus.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Bogus":"x","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-bogus.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-bogus.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-bogus.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-bogus.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Bogus":"x","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-bogus.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-bogus.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-bogus.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-bogus.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j3f() {
        String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","Type":"Regular","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-type.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-type.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-type.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-type.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{"Name":"Synthetic","Type":"Regular","attributes":{"type":"Group"}}}', Case.class); o+='ow.Case.g-type.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.g-type.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.g-type.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.g-type.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Task c=(Task)JSON.deserialize('{"Owner":{"Name":"Synthetic","Type":"Regular","attributes":{"type":"Group"}}}', Task.class); o+='ow.Task.g-type.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.g-type.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.g-type.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.g-type.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4a() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.u-first=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.u-first.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.u-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.u-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.u-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}]', List<Case>.class); o+='ow4.list.u-first=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.u-first.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.u-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}}', Map<String,Case>.class); o+='ow4.map.u-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}]]', List<List<Case>>.class); o+='ow4.listlist.u-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.u-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}', SObject.class); o+='ow4.sobj.u-first=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.u-first.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.u-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobj.u-first=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.u-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.u-first=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.u-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.u-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4b() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.g-first=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.g-first.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.g-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.g-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.g-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}]', List<Case>.class); o+='ow4.list.g-first=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.g-first.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.g-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}}', Map<String,Case>.class); o+='ow4.map.g-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}]]', List<List<Case>>.class); o+='ow4.listlist.g-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.g-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.g-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4c() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.g-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.g-name.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.g-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.g-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.g-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}]', List<Case>.class); o+='ow4.list.g-name=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.g-name.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.g-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}}', Map<String,Case>.class); o+='ow4.map.g-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}]]', List<List<Case>>.class); o+='ow4.listlist.g-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.g-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}', SObject.class); o+='ow4.sobj.g-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.g-name.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.g-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}]', List<SObject>.class); o+='ow4.listsobj.g-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.g-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.g-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"Name":"Synthetic","attributes":{"type":"Group"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.g-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.g-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4d() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.a-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.a-name.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.a-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.a-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.a-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}]', List<Case>.class); o+='ow4.list.a-name=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.a-name.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.a-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}}', Map<String,Case>.class); o+='ow4.map.a-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}]]', List<List<Case>>.class); o+='ow4.listlist.a-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.a-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}', SObject.class); o+='ow4.sobj.a-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.a-name.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.a-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}]', List<SObject>.class); o+='ow4.listsobj.a-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.a-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.a-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.a-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.a-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4e() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada"}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.none-first=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.none-first.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.none-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada"}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.none-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"FirstName":"Ada"}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.none-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"FirstName":"Ada"}}]', List<Case>.class); o+='ow4.list.none-first=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.none-first.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.none-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"FirstName":"Ada"}}}', Map<String,Case>.class); o+='ow4.map.none-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"FirstName":"Ada"}}]]', List<List<Case>>.class); o+='ow4.listlist.none-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"FirstName":"Ada"}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.none-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"FirstName":"Ada"}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.none-first=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4f() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.u-bogus=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.u-bogus.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.u-bogus.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.u-bogus=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.u-bogus=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}]', List<Case>.class); o+='ow4.list.u-bogus=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.u-bogus.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.u-bogus.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}}', Map<String,Case>.class); o+='ow4.map.u-bogus=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}]]', List<List<Case>>.class); o+='ow4.listlist.u-bogus=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.u-bogus=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"Bogus":"x","attributes":{"type":"User"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.u-bogus=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4g() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.g-name-extra=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.g-name-extra.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.g-name-extra.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.g-name-extra=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.g-name-extra=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}]', List<Case>.class); o+='ow4.list.g-name-extra=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.g-name-extra.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.g-name-extra.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}}', Map<String,Case>.class); o+='ow4.map.g-name-extra=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}]]', List<List<Case>>.class); o+='ow4.listlist.g-name-extra=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.g-name-extra=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.g-name-extra=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_j4h() {
        String o = '';
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}'); p.nextToken(); Case c=(Case)p.readValueAs(Case.class); o+='ow4.parser.u-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.parser.u-name.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.parser.u-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.parser.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}'); p.nextToken(); Task c=(Task)p.readValueAs(Task.class); o+='ow4.parsertask.u-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parsertask.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{JSONParser p=JSON.createParser('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}'); p.nextToken(); Object c=p.readValueAsStrict(Case.class); o+='ow4.parserstrict.u-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.parserstrict.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<Case> l=(List<Case>)JSON.deserialize('[{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}]', List<Case>.class); o+='ow4.list.u-name=OK '+JSON.serialize(l)+'\n'; try{ o+='ow4.list.u-name.type='+String.valueOf(l[0].Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.list.u-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.list.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,Case> m=(Map<String,Case>)JSON.deserialize('{"k":{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}}', Map<String,Case>.class); o+='ow4.map.u-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.map.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<List<Case>> m=(List<List<Case>>)JSON.deserialize('[[{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}]]', List<List<Case>>.class); o+='ow4.listlist.u-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.listlist.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,List<Case>> m=(Map<String,List<Case>>)JSON.deserialize('{"k":[{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}]}', Map<String,List<Case>>.class); o+='ow4.maplist.u-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.maplist.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}', SObject.class); o+='ow4.sobj.u-name=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.u-name.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.u-name.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobj.u-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.u-name=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.u-name=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object u=JSON.deserializeUntyped('{"Owner":{"Name":"Synthetic","attributes":{"type":"User"}}}'); Map<String,Object> um=(Map<String,Object>)u; Case c=(Case)JSON.deserialize(JSON.serialize(um), Case.class); o+='ow4.untypedwrap.u-name=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='ow4.untypedwrap.u-name=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}

        return o;
    }
    static String g_h1a() {
        String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,4,23,30,0), Datetime.newInstanceGmt(1582,10,15,0,30,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }

        return o;
    }
    static String g_h1b() {
        String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,14,23,30,0), Datetime.newInstanceGmt(1582,10,10,12,0,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }

        return o;
    }
    static String g_h1c() {
        String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1500,2,28,23,30,0), Datetime.newInstanceGmt(1000,1,1,12,0,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }

        return o;
    }
    static String g_h1d() {
        String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1583,1,1,0,30,0), Datetime.newInstanceGmt(1400,6,15,0,30,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }

        return o;
    }
    static String g_h1e() {
        String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(2026,3,8,10,30,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }

        return o;
    }
    static String g_h2a() {
        String o = '';

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,4,23,30,0), Datetime.newInstanceGmt(1582,10,15,0,30,0), Datetime.newInstanceGmt(1400,6,15,12,0,0), Datetime.newInstanceGmt(2026,3,8,10,30,0) };
        List<String> specs = new List<String>{ 'en_US|en_US|America/Los_Angeles', 'de_DE|en_US|America/Los_Angeles', 'en_US|de|America/Los_Angeles', 'fr_FR|en_US|America/Los_Angeles', 'en_US|fr|America/Los_Angeles' };
        Integer n = 0;
        for (String sp : specs) {
            List<String> p = sp.split('\\|');
            n++;
            User u = new User(Alias='g2ph' + n, Email='g2ph' + n + '@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey=p[1], LocaleSidKey=p[0], ProfileId=pf.Id, TimeZoneSidKey=p[2], Username='g2ph' + n + String.valueOf(Crypto.getRandomInteger()) + '@example.invalid');
            try { insert u; } catch (Exception e) { o += 'h2.' + sp + '.insert=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; continue; }
            System.runAs(u) {
                for (Datetime d : ds) {
                    String k = d.formatGmt('yyyy-MM-dd HH:mm');
                    try { o += 'h2.' + sp + '.' + k + '.local=' + d.format('EEEE|EEE|E|MMMM|MMM|u|yyyy-MM-dd HH:mm') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.gmt=' + d.formatGmt('EEEE|EEE|E|MMMM|MMM|u') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.tz=' + d.format('EEEE|E|u|yyyy-MM-dd HH:mm', 'Pacific/Kiritimati') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.tz=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }

        return o;
    }
    static String g_h2b() {
        String o = '';

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,4,23,30,0), Datetime.newInstanceGmt(1582,10,15,0,30,0), Datetime.newInstanceGmt(1400,6,15,12,0,0), Datetime.newInstanceGmt(2026,3,8,10,30,0) };
        List<String> specs = new List<String>{ 'es_ES|en_US|America/Los_Angeles', 'ja_JP|en_US|America/Los_Angeles', 'en_US|ja|America/Los_Angeles', 'sv_SE|en_US|America/Los_Angeles', 'zh_CN|en_US|America/Los_Angeles' };
        Integer n = 0;
        for (String sp : specs) {
            List<String> p = sp.split('\\|');
            n++;
            User u = new User(Alias='g2ph' + n, Email='g2ph' + n + '@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey=p[1], LocaleSidKey=p[0], ProfileId=pf.Id, TimeZoneSidKey=p[2], Username='g2ph' + n + String.valueOf(Crypto.getRandomInteger()) + '@example.invalid');
            try { insert u; } catch (Exception e) { o += 'h2.' + sp + '.insert=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; continue; }
            System.runAs(u) {
                for (Datetime d : ds) {
                    String k = d.formatGmt('yyyy-MM-dd HH:mm');
                    try { o += 'h2.' + sp + '.' + k + '.local=' + d.format('EEEE|EEE|E|MMMM|MMM|u|yyyy-MM-dd HH:mm') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.gmt=' + d.formatGmt('EEEE|EEE|E|MMMM|MMM|u') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.tz=' + d.format('EEEE|E|u|yyyy-MM-dd HH:mm', 'Pacific/Kiritimati') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.tz=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }

        return o;
    }
    static String g_h2c() {
        String o = '';

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,4,23,30,0), Datetime.newInstanceGmt(1582,10,15,0,30,0), Datetime.newInstanceGmt(1400,6,15,12,0,0), Datetime.newInstanceGmt(2026,3,8,10,30,0) };
        List<String> specs = new List<String>{ 'no_NO|en_US|America/Los_Angeles', 'de_DE|de|America/Los_Angeles', 'fr_FR|es|America/Los_Angeles', 'en_GB|en_US|America/Los_Angeles', 'en_US|en_US|Pacific/Kiritimati' };
        Integer n = 0;
        for (String sp : specs) {
            List<String> p = sp.split('\\|');
            n++;
            User u = new User(Alias='g2ph' + n, Email='g2ph' + n + '@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey=p[1], LocaleSidKey=p[0], ProfileId=pf.Id, TimeZoneSidKey=p[2], Username='g2ph' + n + String.valueOf(Crypto.getRandomInteger()) + '@example.invalid');
            try { insert u; } catch (Exception e) { o += 'h2.' + sp + '.insert=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; continue; }
            System.runAs(u) {
                for (Datetime d : ds) {
                    String k = d.formatGmt('yyyy-MM-dd HH:mm');
                    try { o += 'h2.' + sp + '.' + k + '.local=' + d.format('EEEE|EEE|E|MMMM|MMM|u|yyyy-MM-dd HH:mm') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.gmt=' + d.formatGmt('EEEE|EEE|E|MMMM|MMM|u') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.tz=' + d.format('EEEE|E|u|yyyy-MM-dd HH:mm', 'Pacific/Kiritimati') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.tz=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }

        return o;
    }
    static String g_h2d() {
        String o = '';

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,4,23,30,0), Datetime.newInstanceGmt(1582,10,15,0,30,0), Datetime.newInstanceGmt(1400,6,15,12,0,0), Datetime.newInstanceGmt(2026,3,8,10,30,0) };
        List<String> specs = new List<String>{ 'en_US|en_US|Pacific/Pago_Pago', 'en_US|en_US|Asia/Kolkata', 'de_DE|de|Pacific/Kiritimati', 'ja_JP|en_US|Pacific/Pago_Pago' };
        Integer n = 0;
        for (String sp : specs) {
            List<String> p = sp.split('\\|');
            n++;
            User u = new User(Alias='g2ph' + n, Email='g2ph' + n + '@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey=p[1], LocaleSidKey=p[0], ProfileId=pf.Id, TimeZoneSidKey=p[2], Username='g2ph' + n + String.valueOf(Crypto.getRandomInteger()) + '@example.invalid');
            try { insert u; } catch (Exception e) { o += 'h2.' + sp + '.insert=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; continue; }
            System.runAs(u) {
                for (Datetime d : ds) {
                    String k = d.formatGmt('yyyy-MM-dd HH:mm');
                    try { o += 'h2.' + sp + '.' + k + '.local=' + d.format('EEEE|EEE|E|MMMM|MMM|u|yyyy-MM-dd HH:mm') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.gmt=' + d.formatGmt('EEEE|EEE|E|MMMM|MMM|u') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.tz=' + d.format('EEEE|E|u|yyyy-MM-dd HH:mm', 'Pacific/Kiritimati') + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.tz=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                    try { o += 'h2.' + sp + '.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h2.' + sp + '.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
                }
            }
        }

        return o;
    }
    static String g_e1a() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e1.user', new String[]{uid}, null, '', false);
        o += send('e1.contactEmail', new String[]{String.valueOf(cE.Id)}, null, '', false);
        o += send('e1.contactNoEmail', new String[]{String.valueOf(cN.Id)}, null, '', false);
        o += send('e1.leadEmail', new String[]{String.valueOf(lE.Id)}, null, '', false);
        o += send('e1.leadNoEmail', new String[]{String.valueOf(lN.Id)}, null, '', false);
        o += send('e1.account', new String[]{String.valueOf(aA.Id)}, null, '', false);
        o += send('e1.userAllOrNone', new String[]{uid}, null, '', true);

        return o;
    }
    static String g_e1b() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e1.contactAllOrNone', new String[]{String.valueOf(cE.Id)}, null, '', true);
        o += send('e1.leadAllOrNone', new String[]{String.valueOf(lE.Id)}, null, '', true);
        o += send('e1.accountAllOrNone', new String[]{String.valueOf(aA.Id)}, null, '', true);
        o += send('e1.contactPlusAddr', new String[]{String.valueOf(cE.Id), 'synthetic@example.invalid'}, null, '', false);
        o += send('e1.fakeContactId', new String[]{'003000000000000AAA'}, null, '', false);
        o += send('e1.fakeUserId', new String[]{'005000000000000AAA'}, null, '', false);

        return o;
    }
    static String g_e2a() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.contactEmail.noact.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'noact', false);
        o += send('e2.contactEmail.noact.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'noact', true);
        o += send('e2.contactNoEmail.noact.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'noact', false);
        o += send('e2.contactNoEmail.noact.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'noact', true);
        o += send('e2.leadEmail.noact.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'noact', false);
        o += send('e2.leadEmail.noact.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'noact', true);
        o += send('e2.leadNoEmail.noact.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'noact', false);
        o += send('e2.leadNoEmail.noact.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'noact', true);

        return o;
    }
    static String g_e2b() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.account.noact.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'noact', false);
        o += send('e2.account.noact.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'noact', true);
        o += send('e2.contactEmail.nosig.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'nosig', false);
        o += send('e2.contactEmail.nosig.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'nosig', true);
        o += send('e2.contactNoEmail.nosig.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'nosig', false);
        o += send('e2.contactNoEmail.nosig.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'nosig', true);
        o += send('e2.leadEmail.nosig.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'nosig', false);
        o += send('e2.leadEmail.nosig.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'nosig', true);

        return o;
    }
    static String g_e2c() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.leadNoEmail.nosig.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'nosig', false);
        o += send('e2.leadNoEmail.nosig.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'nosig', true);
        o += send('e2.account.nosig.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'nosig', false);
        o += send('e2.account.nosig.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'nosig', true);
        o += send('e2.contactEmail.bcc.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'bcc', false);
        o += send('e2.contactEmail.bcc.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'bcc', true);
        o += send('e2.contactNoEmail.bcc.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'bcc', false);
        o += send('e2.contactNoEmail.bcc.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'bcc', true);

        return o;
    }
    static String g_e2d() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.leadEmail.bcc.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'bcc', false);
        o += send('e2.leadEmail.bcc.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'bcc', true);
        o += send('e2.leadNoEmail.bcc.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'bcc', false);
        o += send('e2.leadNoEmail.bcc.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'bcc', true);
        o += send('e2.account.bcc.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'bcc', false);
        o += send('e2.account.bcc.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'bcc', true);
        o += send('e2.contactEmail.sender+reply.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'sender,reply', false);
        o += send('e2.contactEmail.sender+reply.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'sender,reply', true);

        return o;
    }
    static String g_e2e() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.contactNoEmail.sender+reply.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'sender,reply', false);
        o += send('e2.contactNoEmail.sender+reply.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'sender,reply', true);
        o += send('e2.leadEmail.sender+reply.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'sender,reply', false);
        o += send('e2.leadEmail.sender+reply.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'sender,reply', true);
        o += send('e2.leadNoEmail.sender+reply.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'sender,reply', false);
        o += send('e2.leadNoEmail.sender+reply.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'sender,reply', true);
        o += send('e2.account.sender+reply.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'sender,reply', false);
        o += send('e2.account.sender+reply.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'sender,reply', true);

        return o;
    }
    static String g_e2f() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.contactEmail.noact+nosig+bcc.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'noact,nosig,bcc', false);
        o += send('e2.contactEmail.noact+nosig+bcc.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'noact,nosig,bcc', true);
        o += send('e2.contactNoEmail.noact+nosig+bcc.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'noact,nosig,bcc', false);
        o += send('e2.contactNoEmail.noact+nosig+bcc.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'noact,nosig,bcc', true);
        o += send('e2.leadEmail.noact+nosig+bcc.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'noact,nosig,bcc', false);
        o += send('e2.leadEmail.noact+nosig+bcc.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'noact,nosig,bcc', true);
        o += send('e2.leadNoEmail.noact+nosig+bcc.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'noact,nosig,bcc', false);
        o += send('e2.leadNoEmail.noact+nosig+bcc.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'noact,nosig,bcc', true);

        return o;
    }
    static String g_e2g() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.account.noact+nosig+bcc.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'noact,nosig,bcc', false);
        o += send('e2.account.noact+nosig+bcc.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'noact,nosig,bcc', true);
        o += send('e2.contactEmail.act.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'act', false);
        o += send('e2.contactEmail.act.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'act', true);
        o += send('e2.contactNoEmail.act.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'act', false);
        o += send('e2.contactNoEmail.act.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'act', true);
        o += send('e2.leadEmail.act.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'act', false);
        o += send('e2.leadEmail.act.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'act', true);

        return o;
    }
    static String g_e2h() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.leadNoEmail.act.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'act', false);
        o += send('e2.leadNoEmail.act.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'act', true);
        o += send('e2.account.act.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'act', false);
        o += send('e2.account.act.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'act', true);
        o += send('e2.contactEmail.cc.aonfalse', new String[]{String.valueOf(cE.Id)}, null, 'cc', false);
        o += send('e2.contactEmail.cc.aontrue', new String[]{String.valueOf(cE.Id)}, null, 'cc', true);
        o += send('e2.contactNoEmail.cc.aonfalse', new String[]{String.valueOf(cN.Id)}, null, 'cc', false);
        o += send('e2.contactNoEmail.cc.aontrue', new String[]{String.valueOf(cN.Id)}, null, 'cc', true);

        return o;
    }
    static String g_e2i() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e2.leadEmail.cc.aonfalse', new String[]{String.valueOf(lE.Id)}, null, 'cc', false);
        o += send('e2.leadEmail.cc.aontrue', new String[]{String.valueOf(lE.Id)}, null, 'cc', true);
        o += send('e2.leadNoEmail.cc.aonfalse', new String[]{String.valueOf(lN.Id)}, null, 'cc', false);
        o += send('e2.leadNoEmail.cc.aontrue', new String[]{String.valueOf(lN.Id)}, null, 'cc', true);
        o += send('e2.account.cc.aonfalse', new String[]{String.valueOf(aA.Id)}, null, 'cc', false);
        o += send('e2.account.cc.aontrue', new String[]{String.valueOf(aA.Id)}, null, 'cc', true);

        return o;
    }
    static String g_e3a() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e3.targetUserDefault', null, (Id)uid, '', false);
        o += send('e3.targetUserNoAct', null, (Id)uid, 'noact', false);
        o += send('e3.targetUserNoActAon', null, (Id)uid, 'noact', true);
        o += send('e3.targetUserAon', null, (Id)uid, '', true);
        o += send('e3.targetUserNoActNoTreat', null, (Id)uid, 'noact,notreat', false);
        o += send('e3.targetUserNoActBcc', null, (Id)uid, 'noact,bcc', false);
        o += send('e3.targetUserNoActNoSig', null, (Id)uid, 'noact,nosig', false);

        return o;
    }
    static String g_e3b() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e3.targetUserActTreat', null, (Id)uid, 'act,treat', false);
        o += send('e3.targetUserPlusTo', new String[]{'synthetic@example.invalid'}, (Id)uid, 'noact', false);
        o += send('e3.targetContact', null, (Id)String.valueOf(cE.Id), '', false);
        o += send('e3.targetContactNoAct', null, (Id)String.valueOf(cE.Id), 'noact', false);
        o += send('e3.targetLead', null, (Id)String.valueOf(lE.Id), '', false);
        o += send('e3.nullEntry', new String[]{null}, null, '', false);
        o += send('e3.nullEntryAon', new String[]{null}, null, '', true);

        return o;
    }
    static String g_e3c() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());
        o += send('e3.nullEntryNoAct', new String[]{null}, null, 'noact,nosig,bcc', false);
        o += send('e3.nulllist', null, null, '', false);
        o += send('e3.emptylist', new String[]{}, null, '', false);
        o += send('e3.emptyStr', new String[]{''}, null, '', false);
        o += send('e3.nullPlusUser', new String[]{null, uid}, null, '', false);
        o += send('e3.userDup', new String[]{uid, uid}, null, '', false);

        return o;
    }
    static String g_e3ra() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        User ru = new User(Alias='g2pru', Email='g2pru@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=pf.Id, TimeZoneSidKey='America/Los_Angeles', Username='g2pru' + sfx + '@example.invalid');
        insert ru;
        System.runAs(ru) {
            Contact own = new Contact(LastName='Own' + sfx, Email='synthetic@example.invalid'); Database.insert(own, dmo);
            Lead ownL = new Lead(LastName='Own' + sfx, Company='Own' + sfx, Email='synthetic@example.invalid'); Database.insert(ownL, dmo);
            Account ownA = new Account(Name='Own' + sfx); Database.insert(ownA, dmo);
        o += send('e3r.contactOwnedByAdmin', new String[]{String.valueOf(cE.Id)}, null, '', false);
        o += send('e3r.contactOwn', new String[]{String.valueOf(own.Id)}, null, '', false);
        o += send('e3r.contactOwnNoAct', new String[]{String.valueOf(own.Id)}, null, 'noact', false);
        o += send('e3r.leadOwn', new String[]{String.valueOf(ownL.Id)}, null, '', false);
        o += send('e3r.accountOwn', new String[]{String.valueOf(ownA.Id)}, null, '', false);
        }

        return o;
    }
    static String g_e3rb() {
        String o = '';

        Database.DMLOptions dmo = new Database.DMLOptions(); dmo.DuplicateRuleHeader.allowSave = true;
        String sfx = String.valueOf(Crypto.getRandomInteger()).replace('-','9');
        Contact cE = new Contact(LastName='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(cE, dmo);
        Contact cN = new Contact(LastName='Syn2' + sfx); Database.insert(cN, dmo);
        Lead lE = new Lead(LastName='Syn' + sfx, Company='Syn' + sfx, Email='synthetic@example.invalid'); Database.insert(lE, dmo);
        Lead lN = new Lead(LastName='Syn2' + sfx, Company='Syn2' + sfx); Database.insert(lN, dmo);
        Account aA = new Account(Name='Syn' + sfx); Database.insert(aA, dmo);
        String uid = String.valueOf(UserInfo.getUserId());

        Profile pf = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        User ru = new User(Alias='g2pru', Email='g2pru@example.invalid', EmailEncodingKey='UTF-8', LastName='Synthetic', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=pf.Id, TimeZoneSidKey='America/Los_Angeles', Username='g2pru' + sfx + '@example.invalid');
        insert ru;
        System.runAs(ru) {
            Contact own = new Contact(LastName='Own' + sfx, Email='synthetic@example.invalid'); Database.insert(own, dmo);
            Lead ownL = new Lead(LastName='Own' + sfx, Company='Own' + sfx, Email='synthetic@example.invalid'); Database.insert(ownL, dmo);
            Account ownA = new Account(Name='Own' + sfx); Database.insert(ownA, dmo);
        o += send('e3r.accountOwnAon', new String[]{String.valueOf(ownA.Id)}, null, '', true);
        o += send('e3r.runUserTarget', null, (Id)String.valueOf(UserInfo.getUserId()), '', false);
        o += send('e3r.runUserTargetNoAct', null, (Id)String.valueOf(UserInfo.getUserId()), 'noact', false);
        o += send('e3r.runUserTo', new String[]{String.valueOf(UserInfo.getUserId())}, null, '', false);
        o += send('e3r.adminUserTo', new String[]{uid}, null, '', false);
        }

        return o;
    }
    public static String run(String id) {
        if (id == 'j1') { return g_j1() + 'END\n'; }
        if (id == 'j2') { return g_j2() + 'END\n'; }
        if (id == 'e4') { return g_e4() + 'END\n'; }
        if (id == 'e4a') { return g_e4a() + 'END\n'; }
        if (id == 'j3a') { return g_j3a() + 'END\n'; }
        if (id == 'j3b') { return g_j3b() + 'END\n'; }
        if (id == 'j3c') { return g_j3c() + 'END\n'; }
        if (id == 'j3d') { return g_j3d() + 'END\n'; }
        if (id == 'j3e') { return g_j3e() + 'END\n'; }
        if (id == 'j3f') { return g_j3f() + 'END\n'; }
        if (id == 'j4a') { return g_j4a() + 'END\n'; }
        if (id == 'j4b') { return g_j4b() + 'END\n'; }
        if (id == 'j4c') { return g_j4c() + 'END\n'; }
        if (id == 'j4d') { return g_j4d() + 'END\n'; }
        if (id == 'j4e') { return g_j4e() + 'END\n'; }
        if (id == 'j4f') { return g_j4f() + 'END\n'; }
        if (id == 'j4g') { return g_j4g() + 'END\n'; }
        if (id == 'j4h') { return g_j4h() + 'END\n'; }
        if (id == 'h1a') { return g_h1a() + 'END\n'; }
        if (id == 'h1b') { return g_h1b() + 'END\n'; }
        if (id == 'h1c') { return g_h1c() + 'END\n'; }
        if (id == 'h1d') { return g_h1d() + 'END\n'; }
        if (id == 'h1e') { return g_h1e() + 'END\n'; }
        if (id == 'h2a') { return g_h2a() + 'END\n'; }
        if (id == 'h2b') { return g_h2b() + 'END\n'; }
        if (id == 'h2c') { return g_h2c() + 'END\n'; }
        if (id == 'h2d') { return g_h2d() + 'END\n'; }
        if (id == 'e1a') { return g_e1a() + 'END\n'; }
        if (id == 'e1b') { return g_e1b() + 'END\n'; }
        if (id == 'e2a') { return g_e2a() + 'END\n'; }
        if (id == 'e2b') { return g_e2b() + 'END\n'; }
        if (id == 'e2c') { return g_e2c() + 'END\n'; }
        if (id == 'e2d') { return g_e2d() + 'END\n'; }
        if (id == 'e2e') { return g_e2e() + 'END\n'; }
        if (id == 'e2f') { return g_e2f() + 'END\n'; }
        if (id == 'e2g') { return g_e2g() + 'END\n'; }
        if (id == 'e2h') { return g_e2h() + 'END\n'; }
        if (id == 'e2i') { return g_e2i() + 'END\n'; }
        if (id == 'e3a') { return g_e3a() + 'END\n'; }
        if (id == 'e3b') { return g_e3b() + 'END\n'; }
        if (id == 'e3c') { return g_e3c() + 'END\n'; }
        if (id == 'e3ra') { return g_e3ra() + 'END\n'; }
        if (id == 'e3rb') { return g_e3rb() + 'END\n'; }
        return '';
    }
}
