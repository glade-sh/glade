public class UowReadCompare {
    public void run() {
        Database.UnitOfWork w = new Database.UnitOfWork();
        Boolean b = w == null;
    }
}
