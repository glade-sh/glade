trigger G4CastTrigger__API__ on Account (before insert) {
    for (Account row : Trigger.new) {
        if (row.Name != 'G4CastTrigger__API__') continue;
        List<Boolean> typed = new List<Boolean>{ true };
        List<Object> viewed = typed;
        Object boxed = viewed;
        try {
            Account record = (Account) boxed;
        } catch (Exception failure) {
            row.addError(failure.getTypeName() + ': ' + failure.getMessage());
        }
    }
}
