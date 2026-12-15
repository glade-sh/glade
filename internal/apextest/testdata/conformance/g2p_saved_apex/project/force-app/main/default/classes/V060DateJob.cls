public class V060DateJob implements Queueable {
    public void execute(QueueableContext context) {
        Datetime input = Datetime.newInstanceGmt(2022, 6, 16, 6, 45, 0);
        Date observed = Date.valueOf(input);
        Date control = Date.newInstance(2022, 6, 16);
        insert new Account(Name='V060-date-async', Description='date=' + observed + '|control=' + control);
    }
}
