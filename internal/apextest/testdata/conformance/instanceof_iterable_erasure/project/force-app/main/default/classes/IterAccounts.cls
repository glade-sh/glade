public class IterAccounts implements Iterable<Account> {
    public Iterator<Account> iterator() {
        return new List<Account>().iterator();
    }
}
