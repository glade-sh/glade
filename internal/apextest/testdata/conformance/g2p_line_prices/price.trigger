trigger G244PriceAPI on OpportunityLineItem (after insert) {
    for (OpportunityLineItem line : Trigger.new) {
        if (line.Description == 'G244 trigger API') {
            line.addError('G244TRIGGER=' + JSON.serialize(line.UnitPrice) + ',' + JSON.serialize(line.TotalPrice));
        }
    }
}
