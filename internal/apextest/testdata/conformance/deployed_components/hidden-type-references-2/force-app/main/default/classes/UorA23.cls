public class UorA23 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        take(nope);
        take(w);
        return null;
    }
}
