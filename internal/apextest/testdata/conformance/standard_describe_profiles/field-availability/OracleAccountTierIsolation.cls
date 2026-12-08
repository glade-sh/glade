@IsTest private class OracleAccountTierIsolation {
 @IsTest static void observe() {
  Boolean present = Schema.SObjectType.Account.fields.getMap().containsKey('Tier');
  System.assert(false, 'FIELD|Account.Tier|' + present);
 }
}
