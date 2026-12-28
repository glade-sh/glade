@IsTest private class SideMailTest {
    @IsTest static void onemailbad() { System.assert(false, 'ROWS\none mail bad: ' + SideRows.one('mail','bad')); }
    @IsTest static void manymailbad() { System.assert(false, 'ROWS\nmany mail bad: ' + SideRows.many('mail','bad')); }
    @IsTest static void onemailboom() { System.assert(false, 'ROWS\none mail boom: ' + SideRows.one('mail','boom')); }
    @IsTest static void manymailboom() { System.assert(false, 'ROWS\nmany mail boom: ' + SideRows.many('mail','boom')); }
    @IsTest static void onemailok() { System.assert(false, 'ROWS\none mail ok: ' + SideRows.one('mail','ok')); }
    @IsTest static void onepostbad() { System.assert(false, 'ROWS\none post bad: ' + SideRows.one('post','bad')); }
    @IsTest static void manypostbad() { System.assert(false, 'ROWS\nmany post bad: ' + SideRows.many('post','bad')); }
    @IsTest static void onepostboom() { System.assert(false, 'ROWS\none post boom: ' + SideRows.one('post','boom')); }
    @IsTest static void manypostboom() { System.assert(false, 'ROWS\nmany post boom: ' + SideRows.many('post','boom')); }
    @IsTest static void onepostok() { System.assert(false, 'ROWS\none post ok: ' + SideRows.one('post','ok')); }
}
