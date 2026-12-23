public class UorAList {
    public void take(Object o) {}
    public void run() {
        List<Database.UnitOfWork> w = null;
        take(w);
        take(w);
        take(w[0]);
        w = null;
        w.size();
    }
}
