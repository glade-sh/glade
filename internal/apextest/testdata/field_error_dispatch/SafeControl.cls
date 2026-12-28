public class SafeControl {
    public static void check(Schema.Contact c) { c.LastName?.addError('real'); }
}
