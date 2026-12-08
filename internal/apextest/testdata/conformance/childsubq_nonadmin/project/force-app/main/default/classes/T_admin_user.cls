@IsTest private class T_admin_user {
 @IsTest static void t() { System.assertEquals('', 'OBS\n' + ChildProbe.run('user')); }
}
