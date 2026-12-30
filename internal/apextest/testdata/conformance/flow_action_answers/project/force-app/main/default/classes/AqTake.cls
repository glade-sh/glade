public class AqTake { @InvocableMethod(label='AqTake') public static void call(List<String> vals) { for (String v : vals) AqLog.calls.add('got ' + AqLog.show(v)); } }
