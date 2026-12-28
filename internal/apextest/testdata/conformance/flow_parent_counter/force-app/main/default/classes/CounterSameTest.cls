@IsTest private class CounterSameTest {
    @IsTest static void three() { System.assert(false, 'ROWS\nafter 3: ' + CounterRows.run(new List<String>{'counta'}, 3, 1)); }
    @IsTest static void many() { System.assert(false, 'ROWS\nafter 201: ' + CounterRows.run(new List<String>{'counta'}, 201, 1)); }
    @IsTest static void pairs() { System.assert(false, 'ROWS\nafter 4 two parents: ' + CounterRows.run(new List<String>{'counta'}, 4, 2)); }
}
