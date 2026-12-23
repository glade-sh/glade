public class Uov08 {
    public void take(Object o) {}
    public void run(UovHost h) {
        UovHost.Hid w;
        do { take(1); } while (w == null);
        while (w.y() == 1) { take(1); }
        for (UovHost.Hid i = nope; i != null; i = i.next) { take(i); }
        for (Integer i = 0, j = w.x; i < w.x; i += w.x) { take(j); }
        List<Account> l = [SELECT Id FROM Account WHERE Name = :w AND Id = :h.make() LIMIT :nope];
        insert w;
        System.runAs(w) { take(1); }
        try { take(1); } catch (UovHost.Hid e) { take(e); take(nope); }
    }
}
