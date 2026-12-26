public class AftLater {
    public static List<String> held;
    public static void call() {
        held = new List<String>{ 'a' };
        run(held, held);
        held.add('b');
    }
    @future
    public static void run(List<String> one, List<String> two) {
        one.add('j');
        String seen = 'future ' + String.join(one, '') + ' ' + String.join(two, '') + ' same ' + (one === two) + ' held ' + (one === held);
        System.debug('SEEN ' + seen);
        System.assert(false, 'ROWS\nin the future method: ' + seen);
    }
}
