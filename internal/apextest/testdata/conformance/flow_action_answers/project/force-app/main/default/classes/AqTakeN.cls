public class AqTakeN { @InvocableMethod(label='AqTakeN') public static void call(List<Decimal> vals) { for (Decimal v : vals) AqLog.calls.add('got ' + v); } }
