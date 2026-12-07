@IsTest
private class CaseAssignmentProbeTest {
    @IsTest static void header() {
        System.assertEquals('true|true|true|false', CaseAssignmentProbe.observe(true, 'Rule match'));
    }

    @IsTest static void control() {
        System.assertEquals('true|true|false|true', CaseAssignmentProbe.observe(false, 'Rule match'));
    }

    @IsTest static void miss() {
        System.assertEquals('true|true|false|true', CaseAssignmentProbe.observe(true, 'Rule miss'));
    }
}
