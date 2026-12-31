public class LgQueue implements Queueable { public void execute(QueueableContext c) { System.attachFinalizer(new LgFinal()); System.debug('LG|job cpu=' + Limits.getCpuTime()); } }
