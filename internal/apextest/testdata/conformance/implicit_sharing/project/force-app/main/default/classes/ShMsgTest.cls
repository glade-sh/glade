@IsTest private class ShMsgTest {
    static void go(String level, String kids, String how) {
        Id p = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id; List<User> l = new List<User>();
        for (String k : new List<String>{ 'own', 'rdr' }) l.add(new User(LastName = 'm' + k, Alias = 'm' + k, Email = 'm@example.invalid', Username = k + Crypto.getRandomLong() + '@example.invalid', ProfileId = p, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'));
        System.runAs(new User(Id = UserInfo.getUserId())) { insert l; }
        Account a = new Account(Name = 'a', OwnerId = l[0].Id); insert a; AccountShare s = new AccountShare(AccountId = a.Id, UserOrGroupId = l[1].Id, AccountAccessLevel = level);
        if (kids != 'left') for (String f : new List<String>{ 'ContactAccessLevel', 'CaseAccessLevel', 'OpportunityAccessLevel' }) s.put(f, kids == 'none' ? 'None' : 'Read');
        String o;
        if (how == 'partial') { Database.SaveResult r = Database.insert(s, false); o = r.isSuccess() ? 'success' : r.getErrors().size() + ' ' + r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields(); }
        else { try { insert s; o = 'success'; } catch (DmlException e) { o = e.getTypeName() + ' {' + e.getMessage() + '} dml ' + e.getDmlType(0).name() + ' {' + e.getDmlMessage(0) + '} ' + e.getDmlFieldNames(0); } catch (Exception e) { o = '!' + e.getTypeName() + ' {' + e.getMessage() + '}'; } }
        System.assert(false, 'OBS ' + o);
    }
    @IsTest static void accRead_none_partial() { go('Read', 'none', 'partial'); }
    @IsTest static void accRead_none_statement() { go('Read', 'none', 'statement'); }
    @IsTest static void accRead_left_partial() { go('Read', 'left', 'partial'); }
    @IsTest static void accRead_left_statement() { go('Read', 'left', 'statement'); }
    @IsTest static void accRead_read_partial() { go('Read', 'read', 'partial'); }
    @IsTest static void accRead_read_statement() { go('Read', 'read', 'statement'); }
    @IsTest static void accEdit_none_partial() { go('Edit', 'none', 'partial'); }
    @IsTest static void accEdit_none_statement() { go('Edit', 'none', 'statement'); }
    @IsTest static void accEdit_left_partial() { go('Edit', 'left', 'partial'); }
    @IsTest static void accEdit_left_statement() { go('Edit', 'left', 'statement'); }
    @IsTest static void accEdit_read_partial() { go('Edit', 'read', 'partial'); }
    @IsTest static void accEdit_read_statement() { go('Edit', 'read', 'statement'); }
}
