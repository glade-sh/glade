// What a job does: it fails by itself, or calls the future method that fails.
public class AftAct {
    public static void act(String who, String next) {
        System.debug('SEEN ' + who + ' ' + next);
        if (next == 'fail') {
            System.assert(false, 'ROWS\nin the ' + who + ': ran');
        } else if (next == 'future') {
            AftLater.call();
        } else if (next == 'trigger') {
            insert new Contact(LastName = 'aft');
        } else if (next == 'queueable') {
            System.enqueueJob(new AftQueue('fail'));
        }
    }
}
