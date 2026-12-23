public class UowFor {
    public void run() {
        for (Database.UnitOfWork w = new Database.UnitOfWork(); w != null; ) {
        }
    }
}
