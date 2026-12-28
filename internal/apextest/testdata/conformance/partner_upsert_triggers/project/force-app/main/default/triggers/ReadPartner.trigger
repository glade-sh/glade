trigger ReadPartner on Account (before update) {
    for (Account a : Trigger.new) {
        if (a.Name == 'Changed') a.Description = String.valueOf(a.IsPartner);
    }
}
