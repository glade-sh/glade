@IsTest private class PaFetch__V__ {
    static String say(Exception e) { List<Integer> n = new List<Integer>(); for (String w : e.getMessage().split('[^a-zA-Z0-9]+')) if (w.length() >= 15 && w.startsWith('005')) n.add(w.length()); return e.getTypeName() + ' ' + e.getMessage().replaceAll('005[a-zA-Z0-9]{12,15}', '<id>') + ' idLengths=' + n; }
    static Database.QueryLocator opened; static User u;
    static void open(Integer rows) { u = reader(); List<PaV__c> l = new List<PaV__c>(); for (Integer i = 0; i < rows; i++) l.add(new PaV__c(Name = 'f' + i, OwnerId = u.Id)); insert l; System.runAs(u) { opened = Database.getQueryLocator('SELECT Name FROM PaV__c'); } }
    @IsTest static void locator() {
        open(3); List<String> o = new List<String>(); Database.QueryLocatorIterator it;
        try { it = opened.iterator(); o.add('iterator ok'); } catch (Exception e) { o.add('iterator ' + say(e)); }
        if (it != null) { try { o.add('hasNext ' + it.hasNext()); } catch (Exception e) { o.add('hasNext ' + say(e)); } try { o.add('next ' + it.next().get('Name')); } catch (Exception e) { o.add('next ' + say(e)); } }
        try { o.add('getQuery ' + (opened.getQuery() != null)); } catch (Exception e) { o.add('getQuery ' + say(e)); }
        System.assert(false, 'OBS ' + String.join(o, ' | '));
    }
    @IsTest static void startedByOpener() { open(3); Database.QueryLocatorIterator it; System.runAs(u) { it = opened.iterator(); it.hasNext(); } String s; try { s = 'next ' + it.next().get('Name'); } catch (Exception e) { s = 'next ' + say(e); } System.assert(false, 'OBS ' + s); }
    @IsTest static void cursor() {
        open(3); Database.Cursor c; System.runAs(u) { c = Database.getCursor('SELECT Name FROM PaV__c'); } List<String> o = new List<String>();
        try { o.add('fetch ' + c.fetch(0, 2).size()); } catch (Exception e) { o.add('fetch ' + say(e)); } try { o.add('count ' + c.getNumRecords()); } catch (Exception e) { o.add('count ' + say(e)); } System.assert(false, 'OBS ' + String.join(o, ' | '));
    }
    static User reader() {
        User made;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            made = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, Alias = 'acc2', LastName = 'Acc', Email = 'acc@example.com', Username = 'acc' + Crypto.getRandomLong() + '@example.com.acc', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
            insert made;
            insert new PermissionSetAssignment(AssigneeId = made.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'PaUse'].Id);
        }
        return made;
    }
}
