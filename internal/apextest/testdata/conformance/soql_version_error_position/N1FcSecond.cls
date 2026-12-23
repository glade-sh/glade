@IsTest private class N1FcSecond { @IsTest static void observe() {
  Integer a = 1;
  Integer n = [SELECT Id FROM Account].size() + [SELECT Id FROM Account WHERE Name = 'x' AND FORMULA('AnnualRevenue - NumberOfEmployees') > 5].size();
  System.assert(false, 'OBS|ran');
} }
