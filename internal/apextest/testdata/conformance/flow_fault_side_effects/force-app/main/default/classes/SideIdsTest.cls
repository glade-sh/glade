@IsTest private class SideIdsTest {
    @IsTest static void makerows() { System.assert(false, 'ROWS\nMakeRows: ' + SideRows.collection('MakeRows')); }
    @IsTest static void makethendrop() { System.assert(false, 'ROWS\nMakeThenDrop: ' + SideRows.collection('MakeThenDrop')); }
    @IsTest static void makethenedit() { System.assert(false, 'ROWS\nMakeThenEdit: ' + SideRows.collection('MakeThenEdit')); }
    @IsTest static void single() { System.assert(false, 'ROWS\nMakeOne: ' + SideRows.single()); }
}
