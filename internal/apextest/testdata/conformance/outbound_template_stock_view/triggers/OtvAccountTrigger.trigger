trigger OtvAccountTrigger on Account (after insert) {
    try {
        OtvTriggerState.out = 'rows:' + Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1').size();
    } catch (Exception e) {
        OtvTriggerState.out = e.getTypeName();
    }
}
