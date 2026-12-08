@IsTest private class PITriggerClearTest {
    @IsTest static void probe() {
        List<SObject> plain = PIProbe.accounts('PI clear', 2);
        PIState.submitted = plain;
        PIState.clearSubmitted = true;
        String first = PIProbe.observe(plain, 'system');
        List<SObject> rows = PIProbe.accounts('PI clear', 2);
        rows.add(1, PIProbe.blank('ChatterExtension'));
        PIState.submitted = rows;
        String second = PIProbe.observe(rows, 'system');
        System.assert(false, 'OBS|' + 'plain{' + first + '}mixed{' + second + '}size=' + rows.size() + '|saved=' + [SELECT COUNT() FROM Account WHERE Name LIKE 'PI clear%']);
    }
}