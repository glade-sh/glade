public class UowNull {
    public void run() {
        Database.UnitOfWork w = null;
        Boolean b = w == null;
    }
}
