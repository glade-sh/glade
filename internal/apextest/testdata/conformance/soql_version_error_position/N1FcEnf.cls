@IsTest private class N1FcEnf { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WITH SECURITY_ENFORCED];
  System.assert(false, 'OBS|ran');
} }
