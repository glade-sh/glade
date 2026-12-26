public class Seen {
    static String rows = 'ROWS';
    public static void line(String label, String text) {
        rows += '\n' + label + ': ' + text;
    }
    public static void done() {
        System.assert(false, rows);
    }
}
