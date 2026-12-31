public class FqSay { @InvocableMethod(label='FqSay') public static void call(List<String> vals) { FqLog.fault = String.valueOf(vals); } }
