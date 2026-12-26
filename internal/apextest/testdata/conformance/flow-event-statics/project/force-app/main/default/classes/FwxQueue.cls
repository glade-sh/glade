public class FwxQueue implements Queueable { public void execute(QueueableContext c) { FwxState.seen.add('queue sees ' + FwxState.word); FwxState.word = 'queue'; } }
