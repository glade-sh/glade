@IsTest private class PkTest {
    static PkPar__c p1; static PkPar__c p2; static PkKid__c k;
    static String up(Exception z) { String s = z.getTypeName() + ' {' + z.getMessage() + '}'; if (z instanceof DmlException) s += ' ' + ((DmlException) z).getDmlType(0) + ' ' + ((DmlException) z).getDmlFieldNames(0); return s; }
    static void start() { p1 = new PkPar__c(Name = 'p1', KeyU__c = 'abc'); p2 = new PkPar__c(Name = 'p2', KeyU__c = 'def'); insert new List<PkPar__c>{ p1, p2, new PkPar__c(Name = 't1', KeyN__c = 'twin'), new PkPar__c(Name = 't2', KeyN__c = 'twin') }; k = new PkKid__c(Name = 'k1', KidKey__c = 'k1', Par__c = p2.Id); insert k; }
    static void run(String r, PkPar__c x, Boolean both) {
        PkKid__c d; if (r.startsWith('queried')) { d = [SELECT Name, KidKey__c, Par__c, Par__r.KeyU__c FROM PkKid__c WHERE Id = :k.Id]; d.Name = 'n'; if (r == 'queriedUpsert') d = d.clone(false, true); } else { d = new PkKid__c(Name = 'n'); if (r == 'upsert') d.KidKey__c = 'k1'; else d.Id = k.Id; }
        String e = 'ok'; try { if (both) d.Par__c = p2.Id; d.Par__r = x; if (r == 'database') { Database.SaveResult s = Database.update(new List<PkKid__c>{ d }, false)[0]; e = s.isSuccess() ? 'success' : s.getErrors()[0].getStatusCode() + ' {' + s.getErrors()[0].getMessage() + '} ' + s.getErrors()[0].getFields(); } else if (r.endsWithIgnoreCase('upsert')) upsert d KidKey__c; else update d; } catch (Exception z) { e = up(z); }
        PkKid__c g = [SELECT Name, Par__r.Name, Seen__c FROM PkKid__c WHERE Id = :k.Id]; System.assert(false, 'OBS ' + e + ' | ' + g.Name + ' ' + g.Par__r.Name + ' [' + g.Seen__c + '] ' + PkLog.l + ' | caller Par__c ' + (d.Par__c == null ? 'null' : d.Par__c == p1.Id ? 'p1' : d.Par__c == p2.Id ? 'p2' : 'other') + ' | kids ' + [SELECT COUNT() FROM PkKid__c]);
    }
    @IsTest static void update_found() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('update', x, false); }
    @IsTest static void database_found() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('database', x, false); }
    @IsTest static void upsert_found() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('upsert', x, false); }
    @IsTest static void queried_found() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('queried', x, false); }
    @IsTest static void queriedUpsert_found() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('queriedUpsert', x, false); }
    @IsTest static void update_missing() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'xyz'); run('update', x, false); }
    @IsTest static void database_missing() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'xyz'); run('database', x, false); }
    @IsTest static void upsert_missing() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'xyz'); run('upsert', x, false); }
    @IsTest static void queried_missing() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'xyz'); run('queried', x, false); }
    @IsTest static void queriedUpsert_missing() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'xyz'); run('queriedUpsert', x, false); }
    @IsTest static void update_twice() { start(); PkPar__c x = new PkPar__c(KeyN__c = 'twin'); run('update', x, false); }
    @IsTest static void database_twice() { start(); PkPar__c x = new PkPar__c(KeyN__c = 'twin'); run('database', x, false); }
    @IsTest static void upsert_twice() { start(); PkPar__c x = new PkPar__c(KeyN__c = 'twin'); run('upsert', x, false); }
    @IsTest static void queried_twice() { start(); PkPar__c x = new PkPar__c(KeyN__c = 'twin'); run('queried', x, false); }
    @IsTest static void queriedUpsert_twice() { start(); PkPar__c x = new PkPar__c(KeyN__c = 'twin'); run('queriedUpsert', x, false); }
    @IsTest static void update_nullrel() { start(); PkPar__c x = null; run('update', x, false); }
    @IsTest static void database_nullrel() { start(); PkPar__c x = null; run('database', x, false); }
    @IsTest static void upsert_nullrel() { start(); PkPar__c x = null; run('upsert', x, false); }
    @IsTest static void queried_nullrel() { start(); PkPar__c x = null; run('queried', x, false); }
    @IsTest static void queriedUpsert_nullrel() { start(); PkPar__c x = null; run('queriedUpsert', x, false); }
    @IsTest static void update_bothid() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('update', x, true); }
    @IsTest static void database_bothid() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('database', x, true); }
    @IsTest static void upsert_bothid() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('upsert', x, true); }
    @IsTest static void queried_bothid() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('queried', x, true); }
    @IsTest static void queriedUpsert_bothid() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc'); run('queriedUpsert', x, true); }
    @IsTest static void update_space() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc '); run('update', x, false); }
    @IsTest static void database_space() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc '); run('database', x, false); }
    @IsTest static void upsert_space() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc '); run('upsert', x, false); }
    @IsTest static void queried_space() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc '); run('queried', x, false); }
    @IsTest static void queriedUpsert_space() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc '); run('queriedUpsert', x, false); }
    @IsTest static void update_empty() { start(); PkPar__c x = new PkPar__c(KeyU__c = ''); run('update', x, false); }
    @IsTest static void database_empty() { start(); PkPar__c x = new PkPar__c(KeyU__c = ''); run('database', x, false); }
    @IsTest static void upsert_empty() { start(); PkPar__c x = new PkPar__c(KeyU__c = ''); run('upsert', x, false); }
    @IsTest static void queried_empty() { start(); PkPar__c x = new PkPar__c(KeyU__c = ''); run('queried', x, false); }
    @IsTest static void queriedUpsert_empty() { start(); PkPar__c x = new PkPar__c(KeyU__c = ''); run('queriedUpsert', x, false); }
    @IsTest static void update_same() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'def'); run('update', x, false); }
    @IsTest static void database_same() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'def'); run('database', x, false); }
    @IsTest static void upsert_same() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'def'); run('upsert', x, false); }
    @IsTest static void queried_same() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'def'); run('queried', x, false); }
    @IsTest static void queriedUpsert_same() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'def'); run('queriedUpsert', x, false); }
    @IsTest static void update_byid() { start(); PkPar__c x = new PkPar__c(Id = p1.Id); run('update', x, false); }
    @IsTest static void database_byid() { start(); PkPar__c x = new PkPar__c(Id = p1.Id); run('database', x, false); }
    @IsTest static void upsert_byid() { start(); PkPar__c x = new PkPar__c(Id = p1.Id); run('upsert', x, false); }
    @IsTest static void queried_byid() { start(); PkPar__c x = new PkPar__c(Id = p1.Id); run('queried', x, false); }
    @IsTest static void queriedUpsert_byid() { start(); PkPar__c x = new PkPar__c(Id = p1.Id); run('queriedUpsert', x, false); }
    @IsTest static void update_none() { start(); PkPar__c x = new PkPar__c(); run('update', x, false); }
    @IsTest static void database_none() { start(); PkPar__c x = new PkPar__c(); run('database', x, false); }
    @IsTest static void upsert_none() { start(); PkPar__c x = new PkPar__c(); run('upsert', x, false); }
    @IsTest static void queried_none() { start(); PkPar__c x = new PkPar__c(); run('queried', x, false); }
    @IsTest static void queriedUpsert_none() { start(); PkPar__c x = new PkPar__c(); run('queriedUpsert', x, false); }
    @IsTest static void update_twokeys() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc', KeyN__c = 'twin'); run('update', x, false); }
    @IsTest static void database_twokeys() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc', KeyN__c = 'twin'); run('database', x, false); }
    @IsTest static void upsert_twokeys() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc', KeyN__c = 'twin'); run('upsert', x, false); }
    @IsTest static void queried_twokeys() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc', KeyN__c = 'twin'); run('queried', x, false); }
    @IsTest static void queriedUpsert_twokeys() { start(); PkPar__c x = new PkPar__c(KeyU__c = 'abc', KeyN__c = 'twin'); run('queriedUpsert', x, false); }
    @IsTest static void update_byname() { start(); PkPar__c x = new PkPar__c(Name = 'p1'); run('update', x, false); }
    @IsTest static void database_byname() { start(); PkPar__c x = new PkPar__c(Name = 'p1'); run('database', x, false); }
    @IsTest static void upsert_byname() { start(); PkPar__c x = new PkPar__c(Name = 'p1'); run('upsert', x, false); }
    @IsTest static void queried_byname() { start(); PkPar__c x = new PkPar__c(Name = 'p1'); run('queried', x, false); }
    @IsTest static void queriedUpsert_byname() { start(); PkPar__c x = new PkPar__c(Name = 'p1'); run('queriedUpsert', x, false); }
    @IsTest static void contact_update_found() { Account a1 = new Account(Name = 'a1', PkKey__c = 'abc'), a2 = new Account(Name = 'a2', PkKey__c = 'def'); insert new List<Account>{ a1, a2 }; Contact c = new Contact(LastName = 'c1', AccountId = a2.Id, PkCon__c = 'c'); insert c; String e = 'ok'; Contact d = new Contact(LastName = 'n', Account = new Account(PkKey__c = 'abc')); try { d.Id = c.Id; update d; } catch (Exception z) { e = up(z); } Contact g = [SELECT LastName, Account.Name FROM Contact WHERE Id = :c.Id]; System.assert(false, 'OBS ' + e + ' | ' + g.LastName + ' ' + g.Account.Name); }
    @IsTest static void contact_upsert_found() { Account a1 = new Account(Name = 'a1', PkKey__c = 'abc'), a2 = new Account(Name = 'a2', PkKey__c = 'def'); insert new List<Account>{ a1, a2 }; Contact c = new Contact(LastName = 'c1', AccountId = a2.Id, PkCon__c = 'c'); insert c; String e = 'ok'; Contact d = new Contact(LastName = 'n', Account = new Account(PkKey__c = 'abc')); try { d.PkCon__c = 'c'; upsert d PkCon__c; } catch (Exception z) { e = up(z); } Contact g = [SELECT LastName, Account.Name FROM Contact WHERE Id = :c.Id]; System.assert(false, 'OBS ' + e + ' | ' + g.LastName + ' ' + g.Account.Name); }
    @IsTest static void contact_update_missing() { Account a1 = new Account(Name = 'a1', PkKey__c = 'abc'), a2 = new Account(Name = 'a2', PkKey__c = 'def'); insert new List<Account>{ a1, a2 }; Contact c = new Contact(LastName = 'c1', AccountId = a2.Id, PkCon__c = 'c'); insert c; String e = 'ok'; Contact d = new Contact(LastName = 'n', Account = new Account(PkKey__c = 'xyz')); try { d.Id = c.Id; update d; } catch (Exception z) { e = up(z); } Contact g = [SELECT LastName, Account.Name FROM Contact WHERE Id = :c.Id]; System.assert(false, 'OBS ' + e + ' | ' + g.LastName + ' ' + g.Account.Name); }
    @IsTest static void contact_upsert_missing() { Account a1 = new Account(Name = 'a1', PkKey__c = 'abc'), a2 = new Account(Name = 'a2', PkKey__c = 'def'); insert new List<Account>{ a1, a2 }; Contact c = new Contact(LastName = 'c1', AccountId = a2.Id, PkCon__c = 'c'); insert c; String e = 'ok'; Contact d = new Contact(LastName = 'n', Account = new Account(PkKey__c = 'xyz')); try { d.PkCon__c = 'c'; upsert d PkCon__c; } catch (Exception z) { e = up(z); } Contact g = [SELECT LastName, Account.Name FROM Contact WHERE Id = :c.Id]; System.assert(false, 'OBS ' + e + ' | ' + g.LastName + ' ' + g.Account.Name); }
}
