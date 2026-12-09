public without sharing class G2DoneJob implements Queueable {
    public void execute(QueueableContext c) { System.assert(false, 'OBS|queue=' + UserInfo.getUserType()); }
    @future public static void later() { System.assert(false, 'OBS|future=' + UserInfo.getUserType()); }
}
