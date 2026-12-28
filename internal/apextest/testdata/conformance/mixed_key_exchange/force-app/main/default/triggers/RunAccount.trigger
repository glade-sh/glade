trigger RunAccount on Account (before insert, after insert, before update, after update) {
    RunLog.calls += Trigger.isBefore ? 'B' : 'A';
}
