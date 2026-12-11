trigger V060Contact on Contact (before insert) {
    private void stamp(Contact row) { row.Description = 'contact-helper'; }
    private void delegateStamp(Contact row) { stamp(row); }
    for (Contact row : Trigger.new) {
        if (row.LastName == 'V060-contact') stamp(row);
        if (row.LastName == 'V060-nested') delegateStamp(row);
    }
}
