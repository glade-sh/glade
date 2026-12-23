public class UowReadCall {
    public void run() {
        Database.UnitOfWork w = new Database.UnitOfWork();
        w.commitWork();
        w.commitWork();
    }
}
