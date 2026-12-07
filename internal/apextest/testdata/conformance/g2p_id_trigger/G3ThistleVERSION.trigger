trigger G3ThistleVERSION on Account (before insert) {
    for (Account seed : Trigger.new) {
        if (seed.Name != 'G3 Thistle VERSION') {
            continue;
        }
        try {
            Id sample = '!@#$%^&*()-_=+?';
            seed.Description = 'accepted';
        } catch (Exception failure) {
            seed.Description = failure.getTypeName();
        }
    }
}
