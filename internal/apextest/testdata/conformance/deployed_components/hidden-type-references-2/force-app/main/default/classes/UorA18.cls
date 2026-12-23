public class UorA18 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        { Object o = w; }
        { Integer w2 = 1; take(w2); take(w); }
        return null;
    }
}
