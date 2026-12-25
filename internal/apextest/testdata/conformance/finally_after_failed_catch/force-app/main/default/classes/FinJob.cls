public class FinJob implements Queueable {
    public String kind;
    public FinJob(String kind) { this.kind = kind; }
    public void execute(QueueableContext context) {
        if (kind == 'call') { FinRun.callInCatch(); }
        if (kind == 'throw') { FinRun.throwInCatch(); }
        if (kind == 'none') { FinRun.tryCall(); }
        if (kind == 'body') { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); } }
    }
}
