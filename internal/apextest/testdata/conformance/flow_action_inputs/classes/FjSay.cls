public class FjSay { @InvocableMethod(label='FjSay') public static void call(List<String> vals) { FjLog.fault = String.valueOf(vals); } }
