public class L2UgFail {
    @InvocableMethod(label='L2UgFail')
    public static void fail(List<Id> ids) { throw new L2UfLog.BoomException('flow boom'); }
}
