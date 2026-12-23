public class CaseTieRelay50 {
    public static String go(Set<Id> ids) {
        List<String> r = new List<String>();
        for (Account a : [SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name]) r.add(CaseTieKit.tag.get(a.Id));
        List<String> d = new List<String>();
        for (Account a : [SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC]) d.add(CaseTieKit.tag.get(a.Id));
        return String.join(r, '|') + ' desc=' + String.join(d, '|');
    }
}
