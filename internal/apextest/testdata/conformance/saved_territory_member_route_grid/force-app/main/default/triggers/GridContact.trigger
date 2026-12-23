trigger GridContact on Contact (before insert) {
    for (Contact c : Trigger.new) {
        if (c.LastName == 'GridProbe' && GridWriter.zoneId != null) {
            GridWriter.last = GridWriter.attempt(GridWriter.one(GridWriter.typed(GridWriter.zoneId)));
        }
    }
}
