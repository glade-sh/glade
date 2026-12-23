@IsTest
private class WcapAvailSteps {
    static final String OBJ = 'WorkCapacityAvailability';
    static void report(String step, String value) { System.assert(false, 'CAPTURE|' + step + '|' + value); }
    @IsTest static void s01Describe() { report('describe', WcapStep.describeField(OBJ)); }
    @IsTest static void s02Required() { report('required', WcapStep.requiredFields(OBJ)); }
    @IsTest static void s03NewSObject() { report('newSObject', WcapStep.populated(WcapStep.fresh(OBJ))); }
    @IsTest static void s04Filled() { report('filled', WcapStep.populated(WcapStep.filled(OBJ))); }
    @IsTest static void s05Parents() { report('parents', String.valueOf(WcapStep.territories().size())); }
    @IsTest static void s06SystemNullLiveLive() { report('systemNLH', WcapStep.systemInsert(OBJ, 'NLH')); }
    @IsTest static void s07PlainNullLiveLive() { report('plainNLH', WcapStep.plainInsert(OBJ, 'NLH')); }
    @IsTest static void s08PlainNullOne() { report('plainN', WcapStep.plainInsert(OBJ, 'N')); }
    @IsTest static void s09PlainLiveOne() { report('plainL', WcapStep.plainInsert(OBJ, 'L')); }
    @IsTest static void s10PlainOmittedOne() { report('plainO', WcapStep.plainInsert(OBJ, 'O')); }
    @IsTest static void s11PlainNullLive() { report('plainNL', WcapStep.plainInsert(OBJ, 'NL')); }
    @IsTest static void s12SystemNullOne() { report('systemN', WcapStep.systemInsert(OBJ, 'N')); }
    @IsTest static void s13PartialNullLiveLive() { report('partialNLH', WcapStep.partialInsert(OBJ, 'NLH')); }
    @IsTest static void s14QueryNullsFirst() { report('query', WcapStep.query(OBJ)); }
}
