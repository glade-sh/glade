public without sharing class G2Job implements Queueable, Finalizer {
    String note;
    Boolean first;
    public G2Job(String note, Boolean first) { this.note = note; this.first = first; }
    public void execute(QueueableContext c) {
        if (first) { System.attachFinalizer(this); }
        G2Recorder.record(note, first ? 'queue' : 'child');
        if (first && !Test.isRunningTest()) { System.enqueueJob(new G2Job(note, false)); }
    }
    public void execute(FinalizerContext c) { G2Recorder.record(note, 'finalizer'); }
    @future public static void later(String note) { G2Recorder.record(note, 'future'); }
}
