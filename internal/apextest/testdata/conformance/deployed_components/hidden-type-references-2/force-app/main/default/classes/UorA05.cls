public class UorA05 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        if (w == null) { take(w); } else { take(w); }
        take(w);
        return null;
    }
}
