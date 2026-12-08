public class G2pQueueable20 implements Queueable {
    public void execute(QueueableContext context) {
        insert new Account(Name='G2p113-queueable-20', Description=G2pUtil.bit(G2pPrefs__c.getOrgDefaults() == null));
    }
}
