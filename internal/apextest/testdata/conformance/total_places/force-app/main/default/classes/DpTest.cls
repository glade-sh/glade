@IsTest private class DpTest {
    static String kind; static SObject up; static List<String> seen = new List<String>();
    static SObject make(String type, Map<String, Object> v) { SObject r = Schema.getGlobalDescribe().get(type).newSObject(); for (String f : v.keySet()) r.put(f, v.get(f)); return r; }
    static SObject row(String name, Object amount) { return make('Dp' + kind + 'C__c', new Map<String, Object>{ 'Name' => name, 'Up__c' => up.Id, 'Amount__c' => amount }); }
    static void step(String name) {
        List<String> kept = new List<String>();
        for (SObject c : Database.query('SELECT Name, Amount__c FROM Dp' + kind + 'C__c ORDER BY Name, Amount__c')) kept.add(DpLog.show('C', c));
        SObject p = Database.query('SELECT Sum__c, Low__c, High__c FROM Dp' + kind + 'P__c');
        seen.add(name + ': ' + String.join(DpLog.log, ' ') + ' query p=' + DpLog.show('P', p) + ' c=' + String.join(kept, ','));
        DpLog.log.clear();
    }
    // Later saves show whether the places of the first value are still there.
    static void go(String k, String name, Object amount) {
        kind = k; up = make('Dp' + k + 'P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up;
        SObject two = row('two', 2); insert two;
        DpLog.active = true;
        SObject first = row(name, amount); insert first; step('insert');
        SObject one = row('one', 1); insert one; step('sibling');
        update make('Dp' + k + 'P__c', new Map<String, Object>{ 'Id' => up.Id, 'Note__c' => 'x' }); step('parent note');
        update make('Dp' + k + 'C__c', new Map<String, Object>{ 'Id' => two.Id, 'Note__c' => 'x' }); step('sibling note');
        update make('Dp' + k + 'C__c', new Map<String, Object>{ 'Id' => two.Id, 'Amount__c' => 3 }); step('sibling amount');
        delete one; step('delete');
        System.assert(false, 'OBS ' + String.join(seen, '\n'));
    }
    @IsTest static void N0_whole() { go('N0', 'plain', 10); }
    @IsTest static void N0_point() { go('N0', 'plain', 10.0); }
    @IsTest static void N0_zeros() { go('N0', 'plain', 10.00); }
    @IsTest static void N0_longer() { go('N0', 'plain', 10.000); }
    @IsTest static void N0_double() { go('N0', 'plain', Double.valueOf(10)); }
    @IsTest static void N0_trigger() { go('N0', 'trigger', 1); }
    @IsTest static void N0_flow() { go('N0', 'flow', 1); }
    @IsTest static void N2_whole() { go('N2', 'plain', 10); }
    @IsTest static void N2_point() { go('N2', 'plain', 10.0); }
    @IsTest static void N2_zeros() { go('N2', 'plain', 10.00); }
    @IsTest static void N2_longer() { go('N2', 'plain', 10.000); }
    @IsTest static void N2_double() { go('N2', 'plain', Double.valueOf(10)); }
    @IsTest static void N2_trigger() { go('N2', 'trigger', 1); }
    @IsTest static void N2_flow() { go('N2', 'flow', 1); }
    @IsTest static void N2_half() { go('N2', 'plain', 10.5); }
    @IsTest static void N2_flowhalf() { go('N2', 'half', 1); }
    @IsTest static void C0_whole() { go('C0', 'plain', 10); }
    @IsTest static void C0_point() { go('C0', 'plain', 10.0); }
    @IsTest static void C0_zeros() { go('C0', 'plain', 10.00); }
    @IsTest static void C0_longer() { go('C0', 'plain', 10.000); }
    @IsTest static void C0_double() { go('C0', 'plain', Double.valueOf(10)); }
    @IsTest static void C0_trigger() { go('C0', 'trigger', 1); }
    @IsTest static void C0_flow() { go('C0', 'flow', 1); }
    @IsTest static void C2_whole() { go('C2', 'plain', 10); }
    @IsTest static void C2_point() { go('C2', 'plain', 10.0); }
    @IsTest static void C2_zeros() { go('C2', 'plain', 10.00); }
    @IsTest static void C2_longer() { go('C2', 'plain', 10.000); }
    @IsTest static void C2_double() { go('C2', 'plain', Double.valueOf(10)); }
    @IsTest static void C2_trigger() { go('C2', 'trigger', 1); }
    @IsTest static void C2_flow() { go('C2', 'flow', 1); }
    @IsTest static void C2_half() { go('C2', 'plain', 10.5); }
    @IsTest static void C2_flowhalf() { go('C2', 'half', 1); }
    @IsTest static void P0_whole() { go('P0', 'plain', 10); }
    @IsTest static void P0_point() { go('P0', 'plain', 10.0); }
    @IsTest static void P0_zeros() { go('P0', 'plain', 10.00); }
    @IsTest static void P0_longer() { go('P0', 'plain', 10.000); }
    @IsTest static void P0_double() { go('P0', 'plain', Double.valueOf(10)); }
    @IsTest static void P0_trigger() { go('P0', 'trigger', 1); }
    @IsTest static void P0_flow() { go('P0', 'flow', 1); }
    // One statement with a value of the caller and one of the flow.
    @IsTest static void N0_mixed() { kind = 'N0'; up = make('DpN0P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; DpLog.active = true; insert new List<SObject>{ row('flow', 1), row('plain', 2), row('plain', 3.00) }; step('insert'); System.assert(false, 'OBS ' + String.join(seen, '\n')); }
    @IsTest static void N2_mixed() { kind = 'N2'; up = make('DpN2P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; DpLog.active = true; insert new List<SObject>{ row('flow', 1), row('plain', 2), row('plain', 3.00) }; step('insert'); System.assert(false, 'OBS ' + String.join(seen, '\n')); }
    @IsTest static void C0_mixed() { kind = 'C0'; up = make('DpC0P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; DpLog.active = true; insert new List<SObject>{ row('flow', 1), row('plain', 2), row('plain', 3.00) }; step('insert'); System.assert(false, 'OBS ' + String.join(seen, '\n')); }
    @IsTest static void C2_mixed() { kind = 'C2'; up = make('DpC2P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; DpLog.active = true; insert new List<SObject>{ row('flow', 1), row('plain', 2), row('plain', 3.00) }; step('insert'); System.assert(false, 'OBS ' + String.join(seen, '\n')); }
    @IsTest static void P0_mixed() { kind = 'P0'; up = make('DpP0P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; DpLog.active = true; insert new List<SObject>{ row('flow', 1), row('plain', 2), row('plain', 3.00) }; step('insert'); System.assert(false, 'OBS ' + String.join(seen, '\n')); }
    @IsTest static void control() { kind = 'N0'; up = make('DpN0P__c', new Map<String, Object>{ 'Name' => 'p' }); insert up; insert row('plain', 3); System.assertEquals(3, [SELECT Sum__c FROM DpN0P__c].Sum__c); }
}
