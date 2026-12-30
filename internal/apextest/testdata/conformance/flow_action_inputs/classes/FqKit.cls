@IsTest public class FqKit {
    static FiTrig__c row(String n, String k, Integer i, Account a) { return new FiTrig__c(Name = n, Kind__c = 'q' + k, Txt__c = 'text' + i, IdTxt__c = a.Id, NumTxt__c = '1' + i, Num__c = 1234 + i - 0.5, NoNum__c = i, Whole__c = i, Big__c = 3000000000L + i, Day__c = Date.newInstance(2026, 1, i), At__c = Datetime.newInstanceGmt(2026, 1, i, 10, 0, 0), Box__c = Math.mod(i, 2) == 1); }
    static void say(String s) { System.assert(false, 'OBS ' + s + ' | calls ' + FqLog.calls.size() + (FqLog.calls.isEmpty() ? '' : ': ' + String.join(FqLog.calls, ' // ')) + (FqLog.fault == null ? '' : ' | fault ' + FqLog.fault)); }
    static Account two() { List<Account> l = new List<Account>{ new Account(Name = 'acc1'), new Account(Name = 'acc2') }; insert l; return l[0]; }
    public static void go(String k, Integer n, Boolean mix) {
        Account a = two(); List<FiTrig__c> l = new List<FiTrig__c>(); for (Integer i = 1; i <= n; i++) l.add(row('r' + i, k, n > 5 ? 1 : i, a)); if (mix) l[1] = new FiTrig__c(Name = 'r2', Kind__c = 'q' + k, IdTxt__c = 'bad', NoNum__c = 2.5);
        List<String> e = new List<String>(); for (Database.SaveResult r : Database.insert(l, false)) e.add(r.isSuccess() ? 'saved' : 'REFUSED ' + r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()); say(n > 5 ? 'n201' : String.join(e, ' / '));
    }
    public static void auto(String k) {
        FiTrig__c r = row('r1', 'none', 1, two()); insert r; r = [SELECT Name, Txt__c, IdTxt__c, NumTxt__c, Num__c, Whole__c, Big__c, Day__c, At__c, Box__c, NoTxt__c, NoNum__c, NoDay__c, NoAt__c FROM FiTrig__c WHERE Id = :r.Id]; String e = 'done';
        try { Flow.Interview.createInterview('Fw_' + k, new Map<String, Object>{ 'rec' => r }).start(); } catch (Exception x) { e = 'FAILED ' + x.getTypeName() + ' ' + x.getMessage(); } say(e);
    }
}
