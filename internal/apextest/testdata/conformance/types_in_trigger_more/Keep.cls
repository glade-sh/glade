public class Keep {
    public class Bucket { public List<String> entries = new List<String>(); }
    public interface Reader { String read(Integer part); }
    public static Reader saved;
    public static List<Reader> items = new List<Reader>();
    public static String log = '';
    public static String inspect(Reader item) {
        String result = '';
        for (Integer i = 0; i < 4; i++) {
            try {
                result += '/' + item.read(i);
            } catch (Exception e) {
                result += '/' + e.getTypeName() + ':' + e.getMessage() + ':' + e.getStackTraceString();
            }
        }
        return result;
    }
    public class Work implements Queueable {
        Reader item;
        public Work(Reader r) { item = r; }
        public void execute(QueueableContext context) {
            insert new Contact(LastName = 'observed', Description = inspect(item));
        }
    }
}
