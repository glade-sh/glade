@IsTest private class WriteTextTest {
    @IsTest static void accepted() { System.assert(false,'ROWS\nlimit: '+WriteText.check('reference','ok','short',false)); }
    @IsTest static void refused() { System.assert(false,'ROWS\nlong: '+WriteText.check('reference','ok','toolong',false)); }
    @IsTest static void named() { System.assert(false,'ROWS\nlong: '+WriteText.check('byname','ok','toolong',false)); }
    @IsTest static void filtered() { System.assert(false,'ROWS\nlong: '+WriteText.check('byid','ok','toolong',false)); }
    @IsTest static void sameName() { System.assert(false,'ROWS\nsame: '+WriteText.check('byname','same','same',true)); }
    @IsTest static void sameId() { System.assert(false,'ROWS\nsame: '+WriteText.check('byid','same','same',true)); }
    @IsTest static void sameParent() { System.assert(false,'ROWS\nsame: '+WriteText.check('reference','same','same',true)); }
}
