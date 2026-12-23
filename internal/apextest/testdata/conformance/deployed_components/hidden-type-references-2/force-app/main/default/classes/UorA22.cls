public class UorA22 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        nope(w);
        take(w);
        return null;
    }
}
