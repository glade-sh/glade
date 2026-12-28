public class EventMark {
    public class Input { @InvocableVariable public String word; }
    public class StopException extends Exception {}
    public static String calls = '';
    @InvocableMethod public static void recordCalls(List<Input> rows) {
        calls += ' M' + rows.size();
        List<Account> markers = new List<Account>();
        Boolean fail = false;
        for (Input row : rows) {
            markers.add(new Account(Name='marker'));
            if (row.word == 'throw') fail = true;
        }
        insert markers;
        if (fail) throw new StopException('stopped');
    }
}
