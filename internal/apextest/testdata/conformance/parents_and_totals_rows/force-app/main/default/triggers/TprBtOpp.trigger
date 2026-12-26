trigger TprBtOpp on Opportunity (before update, after update) {
    if (TprBt.active) for (Integer i = 0; i < Trigger.new.size(); i++) {
        TprBt.events.add((Trigger.isBefore ? 'B' : 'A') + Trigger.old[i].Amount + '>' + Trigger.new[i].Amount);
        if (TprBt.refuse && Trigger.isBefore) Trigger.new[i].addError('refused');
    }
}