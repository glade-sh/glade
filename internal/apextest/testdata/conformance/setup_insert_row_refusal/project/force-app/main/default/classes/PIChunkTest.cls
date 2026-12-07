@IsTest private class PIChunkTest {
    @IsTest static void probe() {
        String plain = PIProbe.observe(PIProbe.accounts('PI plain', 201), 'system');
        List<SObject> rows = new List<SObject>{PIProbe.blank('ChatterExtension')};
        rows.addAll(PIProbe.accounts('PI chunk', 201));
        String mixed = PIProbe.observe(rows, 'system');
        System.assert(false, 'OBS|' + 'plain{' + plain + '}mixed{' + mixed + '}saved=' + [SELECT COUNT() FROM Account WHERE Name LIKE 'PI chunk%']);
    }
}