trigger ElmMailTrigger on Account (after insert) {
    List<Account> updates = new List<Account>();
    for (Account row : Trigger.new) {
        if (row.Name == 'Elm-mail-trigger' && row.Description == null) {
            updates.add(new Account(Id=row.Id,Description=JSON.serialize(ElmEmail.single())));
        }
    }
    if (!updates.isEmpty()) update updates;
}
