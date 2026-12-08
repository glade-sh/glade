User subject = [SELECT Id FROM User WHERE LastName='FirOracleStandard' LIMIT 1];
subject.ProfileId = [SELECT Id FROM Profile WHERE Name='System Administrator' LIMIT 1].Id;
subject.UserRoleId = [SELECT Id FROM UserRole WHERE Name='Fir Oracle Shelf' LIMIT 1].Id;
subject.LastName = 'FirOracleAdministrator';
update subject;
