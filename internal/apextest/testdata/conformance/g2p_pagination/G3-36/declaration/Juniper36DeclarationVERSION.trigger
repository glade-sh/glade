trigger Juniper36DeclarationVERSION on Account (before insert) {
    Database.CursorFetchResult result = null;
    if (result != null) {
        Trigger.new[0].Description = 'Juniper';
    }
}
