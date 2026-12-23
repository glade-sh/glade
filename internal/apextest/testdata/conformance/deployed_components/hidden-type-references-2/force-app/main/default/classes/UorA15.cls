public class UorA15 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        System.debug(w);
        System.debug(w.hashCode());
        w.toString();
        return null;
    }
}
