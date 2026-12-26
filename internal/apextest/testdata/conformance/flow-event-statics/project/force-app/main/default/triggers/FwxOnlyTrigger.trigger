trigger FwxOnlyTrigger on FwxOnly__e (after insert) { FwxState.seen.add('trigger sees ' + FwxState.word); FwxState.word = 'trigger'; }
