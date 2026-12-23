public class UowArg {
    public void run() {
        Database.UnitOfWork w = new Database.UnitOfWork(Database.DeleteFilter.NO_FILTER);
    }
}
