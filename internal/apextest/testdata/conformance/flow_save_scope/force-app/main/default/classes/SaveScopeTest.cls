@IsTest private class SaveScopeTest {
    private static void check(String route, Boolean reject) {
        System.assert(false,'ROWS\nmatch: '+SaveScope.probe(route,reject,false,false)+
            '\nextra: '+SaveScope.probe(route,reject,true,false)+
            '\nmissing: '+SaveScope.probe(route,reject,false,true));
    }
    @IsTest static void refTrigger() { check('reference',true); }
    @IsTest static void idTrigger() { check('byid',true); }
    @IsTest static void nameTrigger() { check('byname',true); }
    @IsTest static void idValidation() { check('byid',false); }
    @IsTest static void nameValidation() { check('byname',false); }
    @IsTest static void removeTrigger() { check('remove',true); }
    @IsTest static void removeAccept() { check('remove',false); }
    @IsTest static void description() { System.assert(false,'ROWS\nfinal: '+SaveScope.repeated()); }
}
