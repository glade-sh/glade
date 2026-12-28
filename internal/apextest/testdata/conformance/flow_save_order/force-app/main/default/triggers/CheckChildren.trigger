trigger CheckChildren on Contact (before update) {
    for (Contact row : Trigger.new) {
        if (row.LastName == 'refuse') row.addError('refused');
    }
}
