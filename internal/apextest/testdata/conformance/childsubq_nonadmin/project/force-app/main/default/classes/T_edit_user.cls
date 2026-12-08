@IsTest private class T_edit_user {
 @IsTest static void t() { User u = ChildProbe.mk('ChildEdit'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('user')); } }
}
