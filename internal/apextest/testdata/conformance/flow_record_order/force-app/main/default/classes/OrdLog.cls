public class OrdLog {
    public static Boolean active = false;
    public static List<String> calls = new List<String>();
    public static void add(String place, List<Account> rows) {
        if (active) {
            String seen = place + ' ';
            if (rows.size() > 10) {
                seen += rows.size() + ' rows';
            } else {
                for (Account a : rows) {
                    seen += a.Description;
                }
            }
            calls.add(seen);
        }
    }
}
