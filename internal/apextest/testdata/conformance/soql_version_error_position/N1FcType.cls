@IsTest private class N1FcType { @IsTest static void observe() {
  Integer a = 1;
  Integer found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
  System.assert(false, 'OBS|ran');
} }
