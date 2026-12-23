@IsTest
private class GpTypedTwo {
    @IsTest static void probe() {
        String r; try { insert new List<Group>{new Group(Name='NP1'), new Group(Name='NP2')}; r = 'ok'; } catch (DmlException e) { r = String.valueOf(e.getDmlType(0)) + '|' + e.getDmlMessage(0); } System.assertEquals('ok', r);
    }
}
