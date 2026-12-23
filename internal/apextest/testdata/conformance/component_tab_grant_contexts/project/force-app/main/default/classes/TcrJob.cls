public class TcrJob implements Queueable {
    public void execute(QueueableContext context) { TcrHelper.lastValue = TcrHelper.obs(); }
}
