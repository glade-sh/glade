@IsTest private class EqualWritesTest {
    @IsTest static void refTrigger() { System.assert(false,'ROWS\nref: '+EqualWrites.probe('reference',false)); }
    @IsTest static void idTrigger() { System.assert(false,'ROWS\nid: '+EqualWrites.probe('byid',false)); }
    @IsTest static void nameTrigger() { System.assert(false,'ROWS\nname: '+EqualWrites.probe('byname',false)); }
    @IsTest static void refValidation() { System.assert(false,'ROWS\nref: '+EqualWrites.probe('reference',true)); }
    @IsTest static void idValidation() { System.assert(false,'ROWS\nid: '+EqualWrites.probe('byid',true)); }
    @IsTest static void nameValidation() { System.assert(false,'ROWS\nname: '+EqualWrites.probe('byname',true)); }
}
