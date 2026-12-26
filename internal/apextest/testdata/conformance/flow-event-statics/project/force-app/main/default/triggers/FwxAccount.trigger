trigger FwxAccount on Account (after insert) { if (Trigger.new[0].Name == 'touch') { FwxState.seen.add('touch sees ' + FwxState.word); FwxState.word = 'touch'; } }
