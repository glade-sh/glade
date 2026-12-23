public class UorA14 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        try { take(w); } catch (Exception e) { take(w); } finally { take(w); }
        return null;
    }
}
