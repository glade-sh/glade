public class FeRun {
    public static String run(List<SObject> l, String shape) {
        String res = '', before = FeState.now();
        try { for (Database.DeleteResult d : Database.delete(l, shape == 'atomic')) res += d.isSuccess() ? '+' : '-'; } catch (DmlException e) { res = 'caught ' + e.getNumDml() + ' ' + e.getDmlMessage(0); }
        return 'result ' + res + ' | before ' + before + ' | after ' + FeState.now() + ' | counter=' + FeState.counter + ' calls=' + String.join(FeState.log, ',');
    }
}
