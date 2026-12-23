public class UowForEach {
    public void run() {
        for (Database.UnitOfWork w : new List<Database.UnitOfWork>()) {
        }
    }
}
