@IsTest private class T_admin_sys {
 @IsTest static void t() { System.assertEquals('', 'OBS\n' + ChildProbe.run('sys')); }
}
