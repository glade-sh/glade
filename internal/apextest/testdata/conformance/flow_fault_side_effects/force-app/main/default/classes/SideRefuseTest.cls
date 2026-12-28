@IsTest private class SideRefuseTest {
    @IsTest static void customall() { System.assert(false, 'ROWS\ncustom all: ' + SideRows.custom(true)); }
    @IsTest static void custompart() { System.assert(false, 'ROWS\ncustom part: ' + SideRows.custom(false)); }
    @IsTest static void selfgood() { System.assert(false, 'ROWS\nselfgood: ' + SideRows.self(new List<String>{'selfgood'}, false)); }
    @IsTest static void selfbad() { System.assert(false, 'ROWS\nselfbad: ' + SideRows.self(new List<String>{'selfbad'}, false)); }
    @IsTest static void selfboom() { System.assert(false, 'ROWS\nselfboom: ' + SideRows.self(new List<String>{'selfboom'}, false)); }
    @IsTest static void selfmanybad() { System.assert(false, 'ROWS\nselfmany bad: ' + SideRows.self(new List<String>{'selfa','selfbad','selfz'}, true)); }
    @IsTest static void selfmanyboom() { System.assert(false, 'ROWS\nselfmany boom: ' + SideRows.self(new List<String>{'selfa','selfboom','selfz'}, true)); }
}
