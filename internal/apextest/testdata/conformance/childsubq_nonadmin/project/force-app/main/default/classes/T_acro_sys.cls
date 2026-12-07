@IsTest private class T_acro_sys {
 @IsTest static void t() { User u = ChildProbe.mk('ChildAcctRO'); System.runAs(u) { System.assertEquals('', 'OBS\n' + ChildProbe.run('sys')); } }
}
