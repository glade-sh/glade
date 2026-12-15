trigger G2FieldsTrigger__API__ on Account (before insert) {
    for (Account a : Trigger.new) {
        if (a.Name == 'G2FieldsTrigger__API__') {
            String observed;
        try {
            List<SObject> rows = Database.query(a.Description);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
            a.Description = observed;
        }
    }
}
