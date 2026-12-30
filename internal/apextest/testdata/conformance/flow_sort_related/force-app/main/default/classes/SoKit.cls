@IsTest public class SoKit {
    static String lim(List<Integer> a) { return 'dml ' + (Limits.getDmlStatements() - a[0]) + ' rows ' + (Limits.getDmlRows() - a[1]) + ' queries ' + (Limits.getQueries() - a[2]) + ' query rows ' + (Limits.getQueryRows() - a[3]); }
    static List<Integer> now() { return new List<Integer>{ Limits.getDmlStatements(), Limits.getDmlRows(), Limits.getQueries(), Limits.getQueryRows() }; }
    static String say(Boolean ok, List<Database.Error> e) { return ok ? 'ok' : e[0].getStatusCode() + ' {' + e[0].getMessage() + '}'; }
    public static void items(String k) {
        insert new List<SoItem__c>{ new SoItem__c(Name = 'i1', Txt__c = 'b', Num__c = 10, Day__c = Date.newInstance(2026, 1, 5), Pick__c = 'z', Box__c = true), new SoItem__c(Name = 'i2', Txt__c = 'A', Num__c = 9, Day__c = Date.newInstance(2025, 12, 31), Pick__c = 'a'), new SoItem__c(Name = 'i3', Txt__c = 'c', Num__c = -1, Day__c = Date.newInstance(2026, 6, 1), Pick__c = 'm', Box__c = true), new SoItem__c(Name = 'i4'), new SoItem__c(Name = 'i5', Txt__c = 'a', Num__c = 9, Day__c = Date.newInstance(2026, 1, 5), Pick__c = 'a') };
        SoSrc__c s = new SoSrc__c(Name = 's', Kind__c = 'sort_' + k); String e = ''; try { insert s; } catch (DmlException x) { e = 'REFUSED ' + x.getDmlType(0) + ' {' + x.getDmlMessage(0) + '}'; } System.assert(false, 'OBS ' + (e == '' ? [SELECT Out__c FROM SoSrc__c WHERE Id = :s.Id].Out__c : e));
    }
    public static void rel(String k, String op, Integer n, String how) {
        List<SoPar__c> p = new List<SoPar__c>(); for (Integer i = 0; i < n; i++) p.add(new SoPar__c(Name = 'p' + i, Note__c = Math.mod(i, 2) == 0 ? 'old' : 'new')); insert p;
        List<SoSrc__c> l = new List<SoSrc__c>(); for (Integer i = 0; i < n; i++) l.add(new SoSrc__c(Name = 's' + i, Kind__c = op == 'insert' ? k : null, Par__c = how == 'none' ? null : how == 'same' ? p[0].Id : p[i].Id));
        if (op != 'insert') { insert l; List<SoKid__c> c = new List<SoKid__c>(); if (how != 'none') for (Integer i = 0; i < n; i++) { c.add(new SoKid__c(Name = 'k' + i + 'a', Src__c = l[i].Id, Note__c = 'old')); c.add(new SoKid__c(Name = 'k' + i + 'b', Src__c = l[i].Id, Note__c = 'new')); } insert c; if (op == 'delete') { for (SoSrc__c s : l) s.Kind__c = k; update l; } }
        SoLog.l.clear(); List<Integer> a = now(); List<String> r = new List<String>();
        if (op == 'insert') { for (Database.SaveResult x : Database.insert(l, false)) r.add(say(x.isSuccess(), x.getErrors())); }
        else if (op == 'update') { for (SoSrc__c s : l) s.Kind__c = k; for (Database.SaveResult x : Database.update(l, false)) r.add(say(x.isSuccess(), x.getErrors())); }
        else for (Database.DeleteResult x : Database.delete(l, false)) r.add(say(x.isSuccess(), x.getErrors()));
        String u = lim(a); String t = String.join(SoLog.l, ' '); List<String> z = new List<String>(); for (SoPar__c x : [SELECT Name, Note__c FROM SoPar__c ORDER BY Name]) z.add(x.Name + '=' + x.Note__c); for (SoKid__c x : [SELECT Name, Note__c FROM SoKid__c ORDER BY Name]) z.add(x.Name + '=' + x.Note__c);
        System.assert(false, 'OBS ' + String.join(r, ' / ') + ' | log ' + t + ' | ' + u + ' | sources left ' + [SELECT COUNT() FROM SoSrc__c] + ', in the bin ' + [SELECT COUNT() FROM SoSrc__c WHERE IsDeleted = true ALL ROWS] + ' | ' + String.join(z, ' '));
    }
}
