public class FfAct {
    public static String fired; public static List<FfRow__c> found;
    public class Req { @InvocableVariable public List<FfRow__c> rows; @InvocableVariable public FfRow__c row; @InvocableVariable public String txt; }
    @InvocableMethod(label='FfAct') public static void call(List<Req> l) { fired = l[0].txt == null ? 'rows' : l[0].txt; found = l[0].rows == null ? new List<FfRow__c>() : l[0].rows; if (l[0].row != null) found.add(l[0].row); }
}
