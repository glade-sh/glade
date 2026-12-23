public class UorA25 {
    public void take(Object o) {}
    public Object give() {
        Database.UnitOfWork w = null;
        List<Account> r = [SELECT Id FROM Account WHERE Name = :w];
        take(w);
        return null;
    }
}
