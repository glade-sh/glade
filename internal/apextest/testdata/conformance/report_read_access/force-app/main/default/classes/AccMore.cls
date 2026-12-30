@IsTest(SeeAllData=true) private class AccMore {
    static String show(Reports.ReportResults r) {
        Reports.ReportFact f = r.getFactMap().get('T!T'); List<String> rows = new List<String>();
        if (f instanceof Reports.ReportFactWithDetails) for (Reports.ReportDetailRow row : ((Reports.ReportFactWithDetails) f).getRows()) { List<String> c = new List<String>(); for (Reports.ReportDataCell x : row.getDataCells()) c.add(x.getLabel() + '/' + (x.getValue() == null ? 'null' : 'value')); rows.add(String.join(c, '+')); }
        rows.sort(); return 'total ' + f.getAggregates()[0].getValue() + ' [' + String.join(rows, ', ') + '] columns ' + r.getReportMetadata().getDetailColumns();
    }
    static List<Report> all() { return [SELECT Id, DeveloperName FROM Report WHERE DeveloperName LIKE 'Acc%' ORDER BY DeveloperName]; }
    static User who() { return [SELECT Id FROM User WHERE Alias = 'acc2']; }
    static String no(Exception e) { return e.getTypeName() + ' ' + e.getMessage(); }
    static List<String> out = new List<String>();
    static void done() { System.assert(false, 'OBS ' + String.join(out, ' | ')); }
    static void seen() {
        for (String o : new List<String>{ 'Account', 'Contact', 'Opportunity' }) { Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get(o).getDescribe(); String n = o == 'Contact' ? 'LastName' : 'Name'; List<String> l = new List<String>(); try { for (SObject r : Database.query('SELECT ' + n + ' FROM ' + o + ' WHERE ' + n + ' IN (\'Mine\', \'Theirs\', \'Own\', \'Private\', \'Shared\', \'Elsewhere\', \'NoAccount\', \'PublicUnder\', \'Alone\', \'Far\', \'Open\', \'Lender\', \'HidF\', \'HidO\', \'Lent\', \'OwnOpp\', \'PrivateOpp\') WITH USER_MODE ORDER BY ' + n)) l.add((String) r.get(n)); } catch (Exception e) { l.add(no(e)); } out.add(o + ' read=' + d.isAccessible() + ' query=' + String.join(l, ',')); }
        out.add('AccountNumber read=' + Account.AccountNumber.getDescribe().isAccessible() + ' Amount read=' + Opportunity.Amount.getDescribe().isAccessible());
    }
    static void run(List<Report> l, String part) { for (Report r : l) if (r.DeveloperName.contains(part)) { try { out.add(r.DeveloperName + '=' + show(Reports.ReportManager.runReport(r.Id, true))); } catch (Exception e) { out.add(r.DeveloperName + '=' + no(e)); } } }
    @IsTest static void describeOnly() { List<Report> l = all(); System.runAs(who()) { seen(); for (Report r : l) try { Reports.ReportDescribeResult d = Reports.ReportManager.describeReport(r.Id); out.add(r.DeveloperName + '=described columns ' + d.getReportMetadata().getDetailColumns() + ' known ' + d.getReportExtendedMetadata().getDetailColumnInfo().keySet()); } catch (Exception e) { out.add(r.DeveloperName + '=' + no(e)); } } done(); }
    @IsTest static void runNow() { List<Report> l = all(); System.runAs(who()) { run(l, 'Acc'); } done(); }
    @IsTest static void runLater() {
        List<Report> l = all();
        System.runAs(who()) { Map<Id, Id> i = new Map<Id, Id>(); Test.startTest(); for (Report r : l) try { i.put(r.Id, Reports.ReportManager.runAsyncReport(r.Id, true).getId()); } catch (Exception e) { out.add(r.DeveloperName + ' start ' + no(e)); } Test.stopTest();
            for (Report r : l) if (i.containsKey(r.Id)) try { Reports.ReportInstance x = Reports.ReportManager.getReportInstance(i.get(r.Id)); out.add(r.DeveloperName + '=' + x.getStatus() + ' ' + show(x.getReportResults())); } catch (Exception e) { out.add(r.DeveloperName + '=' + no(e)); } } done();
    }
    @IsTest static void shareAdded() { List<Report> l = all(); Id u = who().Id; insert new ContactShare(ContactId = [SELECT Id FROM Contact WHERE LastName = 'HidF' LIMIT 1].Id, UserOrGroupId = u, ContactAccessLevel = 'Read'); insert new AccountShare(AccountId = [SELECT Id FROM Account WHERE Name = 'Alone' LIMIT 1].Id, UserOrGroupId = u, AccountAccessLevel = 'Read', OpportunityAccessLevel = 'None'); System.runAs(who()) { seen(); run(l, 'Contacts'); run(l, 'Accounts'); } done(); }
    @IsTest static void shareRemoved() { List<Report> l = all(); delete [SELECT Id FROM ContactShare WHERE Contact.LastName = 'Lent' AND RowCause = 'Manual']; System.runAs(who()) { seen(); run(l, 'Contacts'); } done(); }
    @IsTest static void recordAdded() { List<Report> l = all(); System.runAs(who()) { insert new Contact(LastName = 'NewOwn'); insert new Account(Name = 'NewAcc'); insert new Opportunity(Name = 'NewOpp', Amount = 3, StageName = 'Prospecting', CloseDate = Date.today()); run(l, 'MyContacts'); run(l, 'Opps'); run(l, 'Accounts'); } done(); }
}
