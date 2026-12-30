public class FkSay { @InvocableMethod(label='FkSay') public static void call(List<String> vals) { FkLog.fault = String.valueOf(vals); } }
