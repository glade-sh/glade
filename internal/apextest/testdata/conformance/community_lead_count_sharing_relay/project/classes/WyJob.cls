public class WyJob implements Queueable {
    Id lid;
    Integer mode;
    public WyJob(Id lid, Integer mode) { this.lid = lid; this.mode = mode; }
    public void execute(QueueableContext ctx) { throw new WxSignalException(WyJob.run(lid, mode)); }
    @future public static void later(Id lid, Integer mode) { throw new WxSignalException(WyJob.run(lid, mode)); }
    public static String run(Id lid, Integer mode) {
        return mode == 0 ? WxWithCounter.run(lid) : WxInheritedCounter.run(lid);
    }
}
