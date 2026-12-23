public class UorAEach {
    public void take(Object o) {}
    public void run() {
        for (Database.UnitOfWork w : new List<Database.UnitOfWork>()) {
            take(w);
            take(w);
        }
    }
}
