public class WriteMark {
    public class Input { @InvocableVariable public String word; }
    @InvocableMethod public static void recordCalls(List<Input> rows) {
        WriteLog.events += ' M' + rows.size();
    }
}
