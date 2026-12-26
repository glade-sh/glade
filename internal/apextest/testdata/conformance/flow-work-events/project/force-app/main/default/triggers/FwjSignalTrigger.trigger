trigger FwjSignalTrigger on FwjSignal__e (after insert) { FwjLog.seen.add('event'); }
