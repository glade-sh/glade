trigger RidgeProbe on RidgeKey__c (before insert, before update) {
    RidgeProbeState.visits += Trigger.new.size();
}
