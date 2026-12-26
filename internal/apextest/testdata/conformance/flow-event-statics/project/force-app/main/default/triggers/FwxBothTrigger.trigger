trigger FwxBothTrigger on FwxBoth__e (after insert) { FwxState.seen.add('trigger sees ' + FwxState.word); FwxState.word = 'trigger'; }
