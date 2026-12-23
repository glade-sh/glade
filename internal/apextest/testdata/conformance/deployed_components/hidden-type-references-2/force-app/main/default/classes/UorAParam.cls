public class UorAParam {
    public void take(Object o) {}
    public void run(Database.UnitOfWork w) {
        take(w);
        take(w);
        w = null;
    }
}
