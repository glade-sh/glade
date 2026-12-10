trigger V060Account on Account (before insert) {
    private void stamp(Account row) { row.Description = 'account-helper'; }
    for (Account row : Trigger.new) {
        if (row.Name == 'V060-account') stamp(row);
        if (row.Name == 'V060-date-trigger') {
            Datetime input = Datetime.newInstanceGmt(2022, 6, 16, 6, 45, 0);
            Date observed = Date.valueOf(input);
            Date control = Date.newInstance(2022, 6, 16);
            row.Description = 'date=' + observed + '|control=' + control;
        }
    }
}
