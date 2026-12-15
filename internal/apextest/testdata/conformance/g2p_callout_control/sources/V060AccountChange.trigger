trigger V060AccountChange on AccountChangeEvent (after insert) { V060ChangeCounter.observed += Trigger.new.size(); }
