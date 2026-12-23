public class UorA24 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        throw new DmlException(String.valueOf(w));
        return null;
    }
}
