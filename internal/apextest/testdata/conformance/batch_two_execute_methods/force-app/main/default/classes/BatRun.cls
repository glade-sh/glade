public class BatRun {
    public static List<Account> accounts() { return [SELECT Id, Description FROM Account ORDER BY Name]; }
    public static List<SObject> rows() { return accounts(); }
    public static void mark(List<SObject> scope, String name) { insert new Lead(Company = 'x', LastName = name + ' ' + scope.size()); }
    public static void markText(List<Object> scope, String name) { insert new Lead(Company = 'x', LastName = name + ' ' + scope.size()); }
    public static String told() {
        List<String> all = new List<String>();
        for (Lead c : [SELECT LastName FROM Lead ORDER BY LastName]) { all.add(c.LastName); }
        String ran = all.isEmpty() ? 'nothing ran' : String.join(all, ', '); all.clear();
        for (AsyncApexJob j : [SELECT Status, NumberOfErrors, ExtendedStatus FROM AsyncApexJob]) { all.add(j.Status + ' errors ' + j.NumberOfErrors + (j.ExtendedStatus == null ? '' : ' ' + j.ExtendedStatus)); }
        return ran + '\njobs: ' + String.join(all, ', ');
    }
}
