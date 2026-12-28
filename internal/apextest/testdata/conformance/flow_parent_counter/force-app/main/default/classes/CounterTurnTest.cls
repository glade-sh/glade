@IsTest private class CounterTurnTest {
    @IsTest static void six() { System.assert(false, 'ROWS\nturns 6: ' + CounterRows.run(new List<String>{'counta', 'countb'}, 6, 1)); }
    @IsTest static void many() { System.assert(false, 'ROWS\nturns 201: ' + CounterRows.run(new List<String>{'counta', 'countb'}, 201, 1)); }
    @IsTest static void parents() { System.assert(false, 'ROWS\nturns 6 two parents: ' + CounterRows.run(new List<String>{'counta', 'countb', 'countb'}, 6, 2)); }
}
