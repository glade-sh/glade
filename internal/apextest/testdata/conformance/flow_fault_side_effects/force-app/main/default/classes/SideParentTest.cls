@IsTest private class SideParentTest {
    @IsTest static void onetouchbad() { System.assert(false, 'ROWS\none touch bad: ' + SideRows.one('touch','bad')); }
    @IsTest static void manytouchbad() { System.assert(false, 'ROWS\nmany touch bad: ' + SideRows.many('touch','bad')); }
    @IsTest static void onetouchboom() { System.assert(false, 'ROWS\none touch boom: ' + SideRows.one('touch','boom')); }
    @IsTest static void manytouchboom() { System.assert(false, 'ROWS\nmany touch boom: ' + SideRows.many('touch','boom')); }
}
