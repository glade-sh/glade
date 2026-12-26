trigger AskTrigger on Account (before insert) {
    if (Trigger.new[0].Name == 'in a trigger') {
        Ask.given = Trigger.new[0];
        AskErrors.inTrigger();
    }
}
