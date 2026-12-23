public class UorB25 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        List<Account> r = [SELECT Id FROM Account WHERE Name = :w];
        take(w);
        return null;
    }
}
