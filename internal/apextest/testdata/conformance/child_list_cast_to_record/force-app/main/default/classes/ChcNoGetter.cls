public class ChcNoGetter {
    public static void run(List<Contact> held, Account a) {
        SObject s = (SObject) a.getSObjects('Contacts');
    }
}
