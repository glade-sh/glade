public class HeapRecordHolder {
    public static Account held = new Account(Name = 'held');
    // A record keeps its errors in frames other than the transaction entry.
    public static void addErrors(Account acc) {
        for (Integer i = 0; i < 600; i++) {
            acc.Name.addError('long message ' + 'x'.repeat(i * 300));
        }
    }
    public static void addHeldErrors() {
        for (Integer i = 0; i < 600; i++) {
            held.Name.addError('long message ' + 'x'.repeat(i * 300));
        }
    }
}
