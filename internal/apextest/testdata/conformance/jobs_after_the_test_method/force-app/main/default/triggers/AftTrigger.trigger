trigger AftTrigger on Contact (after insert) {
    if (Trigger.new[0].LastName == 'aft') {
        AftLater.call();
    }
}
