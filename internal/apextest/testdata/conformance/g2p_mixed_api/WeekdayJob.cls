public class WeekdayJob implements Queueable {
    private Id accountId;
    public WeekdayJob(Id accountId) { this.accountId = accountId; }
    public void execute(QueueableContext context) { save(accountId); }
    @future public static void later(Id accountId) { save(accountId); }
    private static void save(Id accountId) {
        String value = Datetime.newInstanceGmt(1500, 2, 28, 12, 0, 0).format('E|EE|EEE|EEEE|EEEEE|u', 'GMT');
        update new Account(Id=accountId, Description=value + '/' + WeekdayFormat.observed());
    }
}
