trigger TprBtLine on OpportunityLineItem (after insert, after update) {
    if (TprBt.active) for (OpportunityLineItem l : Trigger.new) if (l.Description == 'bad') l.addError('bad');
}