@IsTest private class T_edit_sys {
 @IsTest static void t() { User u = ChildProbe.mk('ChildEdit'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('sys')); } }
}
