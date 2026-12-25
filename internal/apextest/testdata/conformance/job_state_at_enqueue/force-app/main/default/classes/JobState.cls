public class JobState {
    public static String trail = '';
    public List<String> names;
    public Object loosely;
    public Map<String, List<String>> byKey;
    public Account record;
    public Account sameRecord;
    public JobState nextOne;
    public static List<String> kept;
    public JobState(List<String> given) { names = given; loosely = given; byKey = new Map<String, List<String>>{ 'k' => given }; record = new Account(Name = 'r'); sameRecord = record; nextOne = this; }
    public void add(String text) { names.add(text); record.Name += text; }
    public String told() { return String.join(names, '') + ' ' + String.join((List<String>) loosely, '') + ' ' + String.join(byKey.get('k'), '') + ' ' + record.Name + ' ' + sameRecord.Name + ' same ' + (names === byKey.get('k')) + (loosely === (Object) names) + (record === sameRecord) + (nextOne === this) + ' static ' + String.join(kept, '') + ' ' + (names === kept); }
    public static void note(String place, String text) { trail += place + ' [' + text + '] '; }
}
