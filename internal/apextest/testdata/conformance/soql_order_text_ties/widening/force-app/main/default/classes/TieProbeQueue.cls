public class TieProbeQueue implements Queueable {
    Set<Id> ids;
    public TieProbeQueue(Set<Id> ids) { this.ids = ids; }
    public void execute(QueueableContext ctx) {
        TieProbeKit.log('queue', TieProbeAsync.both(ids));
    }
}
