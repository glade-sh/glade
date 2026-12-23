public class UorA20 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        switch on 1 { when 1 { take(w); } when else { take(w); } }
        return null;
    }
}
