public class FoState {
    public static List<String> log = new List<String>(); public static Boolean look = false; public static Boolean lim = false; public static Boolean write = false; public static Map<String, Integer> runs = new Map<String, Integer>();
    public static String extra = '';
    public static String tag(SObject o) { SObjectType t = o.getSObjectType(); return (String) o.get(t == Contact.SObjectType || t == Lead.SObjectType ? 'LastName' : 'Name'); }
    public static String few(List<String> l) { return l.size() > 6 ? l.size() + '[' + l[0] + '-' + l[l.size() - 1] + ']' : String.join(l, ' '); }
    public static String names(List<SObject> l) { List<String> n = new List<String>(); for (SObject o : l) n.add(tag(o)); return few(n); }
    public static String stamp() { return lim ? '{' + Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows() + '}' : ''; }
    public static void add(String s) { log.add(s + stamp() + (look ? see() : '')); }
    public static String see() { return ' see{S' + [SELECT COUNT() FROM FoSrc__c] + ' K' + [SELECT COUNT() FROM FoKid__c] + ' P' + [SELECT COUNT() FROM FoPar__c] + ' L' + [SELECT COUNT() FROM FoLog__c] + '}'; }
    public static void run(String kind, Boolean before, Boolean isDelete, List<SObject> olds, List<SObject> news) {
        String k = kind + (isDelete ? 'D' : 'U') + (before ? 'B' : 'A'); Integer n = (runs.containsKey(k) ? runs.get(k) : 0) + 1; runs.put(k, n);
        String s = k + '(' + names(olds) + ')'; List<String> more = new List<String>();
        if (olds.size() <= 6) for (Integer i = 0; i < olds.size(); i++) { String m = show(olds[i], isDelete); if (!isDelete) m += '>' + show(news[i], false); if (m != '' && m != '>') more.add(m); }
        add(s + (more.isEmpty() ? '' : '<' + String.join(more, ' ') + '>'));
        for (SObject o : isDelete ? olds : news) { String stop = (String) o.get('Stop__c');
            if (isDelete && (stop == (before ? 'b' : 'a') + n || stop == (before ? 'before' : 'after') || n > 1 && stop == (before ? 'before2' : 'after2')) || !isDelete && before && stop == 'upd') o.addError('refused ' + stop + ' ' + tag(o)); }
        if (write) insert new FoLog__c(Name = 'by ' + k + ' ' + names(olds));
    }
    static String show(SObject o, Boolean isDelete) { SObjectType t = o.getSObjectType(); if (t == FoSrc__c.SObjectType) { FoSrc__c s = (FoSrc__c) o; String q = ''; if (extra == 'self' && isDelete) { q = ' query '; for (FoSrc__c x : [SELECT Note__c FROM FoSrc__c WHERE Id = :s.Id]) q += x.Note__c; } return s.Note__c == null && q == '' ? '' : s.Note__c + q; }
        if (t == FoPar__c.SObjectType) return 'total ' + ((FoPar__c) o).Total__c;
        if (t == FoKid__c.SObjectType) { FoKid__c k = (FoKid__c) o; String q = 'amt ' + k.Amt__c; if (isDelete) { q += ' total '; for (FoPar__c p : [SELECT Total__c, Cnt__c FROM FoPar__c WHERE Id = :k.Par__c]) q += p.Total__c + ' of ' + p.Cnt__c; } return q; }
        return ''; }
}
