public class UorA10 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        String s = 'a' + w;
        s += w;
        return null;
    }
}
