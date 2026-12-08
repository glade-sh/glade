trigger ProbeEventTrigger on ProbeEvent__e (after insert) {
    ProbeEventSubscriber.mark(Trigger.new);
}
