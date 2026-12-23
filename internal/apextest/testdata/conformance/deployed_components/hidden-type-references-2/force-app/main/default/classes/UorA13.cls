public class UorA13 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        for (Integer i = 0; i < 2; i++) { take(w); }
        while (w != null) { take(w); }
        return null;
    }
}
