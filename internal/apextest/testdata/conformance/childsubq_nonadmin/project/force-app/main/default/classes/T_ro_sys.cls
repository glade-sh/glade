@IsTest private class T_ro_sys {
 @IsTest static void t() { User u = ChildProbe.mk('ChildRO'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('sys')); } }
}
