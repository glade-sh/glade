trigger CtsEvtTrigger on CtsEvt__e (after insert) { CtsHelper.lastValue = CtsHelper.obs(); }
