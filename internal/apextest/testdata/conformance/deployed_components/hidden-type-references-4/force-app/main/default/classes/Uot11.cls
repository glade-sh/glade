public class Uot11 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        UotHost.Hid w;
        System.runAs(w) { take(w); }
        do { take(w); } while (w == null);
        List<Account> r = [SELECT Id FROM Account WHERE Id IN :w LIMIT :w.x];
        List<Account> q = [SELECT Id FROM Account WHERE Name = :h.pub];
        update h.pub;
        upsert w;
        return null;
    }
}
