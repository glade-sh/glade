public class UowReadArg {
    public void run() {
        Database.UnitOfWork w = new Database.UnitOfWork();
        String s = String.valueOf(w);
        String t = String.valueOf(w);
    }
}
