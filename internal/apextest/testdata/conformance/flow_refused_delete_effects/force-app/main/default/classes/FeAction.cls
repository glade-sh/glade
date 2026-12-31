public class FeAction { @InvocableMethod(label='FeAction') public static void call(List<String> names) { FeState.act(names.size()); } }
