@IsTest private class CounterSiblingTest {
    @IsTest static void three() { System.assert(false, 'ROWS\nbefore 3: ' + CounterRows.run(new List<String>{'sib'}, 3, 1)); }
    @IsTest static void many() { System.assert(false, 'ROWS\nbefore 201: ' + CounterRows.run(new List<String>{'sib'}, 201, 1)); }
}
