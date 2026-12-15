trigger U0083EmailMarker on EmailMessage (after insert) {
    for (EmailMessage message : Trigger.new) {
        if (message.Subject == null || !message.Subject.startsWith('U0083 send ')) {
            continue;
        }
        U0083Observer.triggerRows++;
        if (message.ActivityId != null) {
            U0083Observer.linkedRows++;
            U0083Observer.visibleTasks += [SELECT COUNT() FROM Task WHERE Id = :message.ActivityId AND WhatId = :message.RelatedToId];
        }
        System.enqueueJob(new U0083QueueMarker(message.Subject));
        EventBus.publish(new U0083Immediately__e(Token__c = message.Subject));
        EventBus.publish(new U0083AfterCommit__e(Token__c = message.Subject));
        if (message.Subject.contains('Reject')) {
            message.addError('U0083 rejected EmailMessage');
        }
    }
}
