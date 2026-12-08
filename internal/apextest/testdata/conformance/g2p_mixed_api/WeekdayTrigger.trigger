trigger WeekdayTrigger on Account (before insert) {
    for (Account a : Trigger.new) {
        if (a.Name == 'trigger weekday') {
            a.Description = Datetime.newInstanceGmt(1500, 2, 28, 12, 0, 0).format('E|EE|EEE|EEEE|EEEEE|u', 'GMT')
                + '/' + WeekdayFormat.observed();
        }
    }
}
