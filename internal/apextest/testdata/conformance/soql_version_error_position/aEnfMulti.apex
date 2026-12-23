Integer a = 1;
  List<Account> found = [
    SELECT Id
    FROM Account
    WITH SECURITY_ENFORCED
  ];
System.debug('OBS|ran');
