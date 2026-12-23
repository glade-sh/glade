public class UorA03 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        take(w);
        take(w);
        this.take(w);
        return null;
    }
}
