trigger G2Event on G2Event__e (after insert) {
    for (G2Event__e e : Trigger.new) {
        String note = e.Note__c;
        G2Recorder.record(note, 'trigger');
        if (note.startsWith('old:')) {
            G2JobOld.later(note);
            System.enqueueJob(new G2JobOld(note, true));
        } else if (note.startsWith('new:')) {
            G2JobNew.later(note);
            System.enqueueJob(new G2JobNew(note, true));
        } else {
            G2Job.later(note);
            System.enqueueJob(new G2Job(note, true));
        }
    }
}
