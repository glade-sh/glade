public class FwjMark {
  public class Ask { @InvocableVariable public String note; }
  @InvocableMethod public static void mark(List<Ask> asks) { for (Ask a : asks) { FwjLog.act(a.note); } }
}
