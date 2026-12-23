public class WxCountJob implements Queueable {
    Id lid;
    public WxCountJob(Id lid) { this.lid = lid; }
    public void execute(QueueableContext ctx) {
        throw new WxSignalException('q=' + WxSeed.byId(lid) + '|all=' + WxSeed.all());
    }
    @future public static void later(Id lid) {
        throw new WxSignalException('q=' + WxSeed.byId(lid) + '|all=' + WxSeed.all());
    }
}
