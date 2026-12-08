@IsTest private class T_ro_user {
 @IsTest static void t() { User u = ChildProbe.mk('ChildRO'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('user')); } }
}
