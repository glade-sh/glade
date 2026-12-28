@IsTest private class SideActionTest {
    @IsTest static void oneplainboom() { System.assert(false, 'ROWS\none plain boom: ' + SideRows.one('plain','boom')); }
    @IsTest static void manyplainboom() { System.assert(false, 'ROWS\nmany plain boom: ' + SideRows.many('plain','boom')); }
    @IsTest static void oneedgeboom() { System.assert(false, 'ROWS\none edge boom: ' + SideRows.one('edge','boom')); }
    @IsTest static void manyedgeboom() { System.assert(false, 'ROWS\nmany edge boom: ' + SideRows.many('edge','boom')); }
}
