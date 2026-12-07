@IsTest private class T_fld_user {
 @IsTest static void t() { User u = ChildProbe.mk('ChildFld'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('user')); } }
}
