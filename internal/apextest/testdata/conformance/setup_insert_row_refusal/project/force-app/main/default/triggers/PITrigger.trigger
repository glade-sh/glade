trigger PITrigger on Account (before insert, after insert) {
    if (Trigger.isBefore) {
        PIState.beforeSizes.add(Trigger.new.size());
    } else {
        PIState.afterSizes.add(Trigger.new.size());
        if (PIState.clearSubmitted) { PIState.submitted.clear(); }
    }
}