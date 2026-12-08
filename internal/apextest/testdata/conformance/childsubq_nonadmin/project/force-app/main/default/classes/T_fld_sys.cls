@IsTest private class T_fld_sys {
 @IsTest static void t() { User u = ChildProbe.mk('ChildFld'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('sys')); } }
}
