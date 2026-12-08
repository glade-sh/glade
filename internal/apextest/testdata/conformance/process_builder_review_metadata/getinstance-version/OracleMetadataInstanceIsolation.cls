@IsTest private class OracleMetadataInstanceIsolation {
 @IsTest static void observe() {
  Boolean present = FernSwitch__mdt.getInstance('Enabled') != null;
  System.assert(false, 'META_INSTANCE|' + present);
 }
}
