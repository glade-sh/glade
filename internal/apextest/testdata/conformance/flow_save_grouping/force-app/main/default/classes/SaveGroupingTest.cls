@IsTest private class SaveGroupingTest {
    private static void check(String mode, Boolean same, Integer n) {
        System.assert(false,'ROWS\nrefused: '+SaveGrouping.probe(mode,same,n,true)+'\naccepted: '+SaveGrouping.probe(mode,same,n,false));
    }
    @IsTest static void literalOne() { check('literal',false,1); }
    @IsTest static void literalTwo() { check('literal',false,2); }
    @IsTest static void literalMany() { check('literal',false,200); }
    @IsTest static void sameOne() { check('copy',true,1); }
    @IsTest static void sameTwo() { check('copy',true,2); }
    @IsTest static void sameMany() { check('copy',true,200); }
    @IsTest static void differentOne() { check('copy',false,1); }
    @IsTest static void differentTwo() { check('copy',false,2); }
    @IsTest static void differentMany() { check('copy',false,200); }
}
