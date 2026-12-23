public class SpMiss {
    void f(List<Account> l, Account a) {
        Object o = l[0].Name;
        o = a.Phone;
        l[0].Phone = 'x';
    }
}
