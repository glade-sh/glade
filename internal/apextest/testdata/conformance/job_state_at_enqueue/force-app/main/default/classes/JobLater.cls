public class JobLater {
    public static String trail = '';
    public static Boolean loud = false;
    public static List<String> held;
    @future public static void run(List<String> one, List<String> two) {
        one.add('j');
        trail += 'job ' + String.join(one, '') + ' ' + String.join(two, '') + ' same ' + (one === two) + ' held ' + String.join(held, '') + ' ' + (one === held) + '; ';
        System.assert(!loud, 'ROWS\nin the job: ' + trail);
    }
    public static void call() { held = new List<String>{ 'a' }; run(held, held); held.add('b'); }
}
