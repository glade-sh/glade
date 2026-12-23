@IsTest private class PcrRouteTest {
    static final List<String> TYPES = new List<String>{'Swarm', 'ProductItem', 'DevopsEnvDeployment', 'ContentWorkspacePermission', 'LiveChatTranscript'};
    @IsTest static void withSharing() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrShared.go(t, 1, 'statement'));
        System.assert(false, 'withSharing ' + String.join(out, ' ; '));
    }
    @IsTest static void withoutSharing() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrWithout.go(t, 1, 'statement'));
        System.assert(false, 'withoutSharing ' + String.join(out, ' ; '));
    }
    @IsTest static void runAsSelf() {
        List<String> out = new List<String>();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String t : TYPES) out.add(t + '=' + PcrHelper.go(t, 1, 'statement'));
        }
        System.assert(false, 'runAsSelf ' + String.join(out, ' ; '));
    }
    @IsTest static void triggerOrigin() {
        PcrHelper.armed = true;
        insert new Account(Name = 'Trigger origin');
        System.assert(false, 'triggerOrigin ' + PcrHelper.fromTrigger);
    }
    @IsTest static void relayTo60() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrRelay60.go(t, 1, 'statement'));
        System.assert(false, 'relayTo60 ' + String.join(out, ' ; '));
    }
    @IsTest static void relayTo68() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrRelay68.go(t, 1, 'statement'));
        System.assert(false, 'relayTo68 ' + String.join(out, ' ; '));
    }
    @IsTest static void builtHereInsertedAt60() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + (PcrHelper.token(t) == null ? 'ABSENT' : PcrRelay60.run(PcrHelper.rows(t, 1, true), 'statement')));
        System.assert(false, 'builtHereInsertedAt60 ' + String.join(out, ' ; '));
    }
    @IsTest static void explicitNull() {
        List<String> out = new List<String>();
        for (String t : TYPES) {
            Schema.SObjectType token = PcrHelper.token(t);
            if (token == null) { out.add(t + '=ABSENT'); continue; }
            List<SObject> rows = PcrHelper.rows(t, 1, true);
            String target;
            Map<String, Schema.SObjectField> fields = token.getDescribe().fields.getMap();
            List<String> names = new List<String>(fields.keySet());
            names.sort();
            for (String key : names) {
                Schema.DescribeFieldResult f = fields.get(key).getDescribe();
                if (f.isCreateable() && f.isNillable() && f.getType() == Schema.DisplayType.STRING) { target = f.getName(); break; }
            }
            if (target != null) rows[0].put(target, null);
            out.add(t + '[' + target + ']=' + PcrHelper.run(rows, 'statement'));
        }
        System.assert(false, 'explicitNull ' + String.join(out, ' ; '));
    }
    @IsTest static void threeRows() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrHelper.go(t, 3, 'statement') + '/' + PcrHelper.go(t, 3, 'partial'));
        System.assert(false, 'threeRows ' + String.join(out, ' ; '));
    }
    @IsTest static void mixedRows() {
        List<String> out = new List<String>();
        for (String t : TYPES) {
            if (PcrHelper.token(t) == null) { out.add(t + '=ABSENT'); continue; }
            List<SObject> rows = PcrHelper.rows(t, 1, false);
            rows.addAll(PcrHelper.rows(t, 1, true));
            out.add(t + '=' + PcrHelper.run(rows, 'statement') + '/' + PcrHelper.run(rows, 'partial'));
        }
        System.assert(false, 'mixedRows ' + String.join(out, ' ; '));
    }
}
