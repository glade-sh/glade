trigger LocalGuard on GladeRtObj__c (before insert) {
    for (GladeRtObj__c row : Trigger.new) row.addError('local only');
}
