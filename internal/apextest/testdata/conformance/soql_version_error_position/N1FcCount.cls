@IsTest private class N1FcCount { @IsTest static void observe() {
  Integer a = 1;
  System.debug(String.valueOf([ SELECT COUNT() FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5]));
  System.assert(false, 'OBS|ran');
} }
