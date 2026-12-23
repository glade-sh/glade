@IsTest private class QzProbeTest {
 @IsTest static void observeRecordClear() {
  System.assert(false,'OBS|'+JSON.serialize(QzProbe.observe()));
 }
}
