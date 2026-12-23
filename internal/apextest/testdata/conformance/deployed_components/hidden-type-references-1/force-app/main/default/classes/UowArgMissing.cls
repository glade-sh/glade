public class UowArgMissing {
    public void run() {
        Database.UnitOfWork w = new Database.UnitOfWork(new NoSuchType());
    }
}
