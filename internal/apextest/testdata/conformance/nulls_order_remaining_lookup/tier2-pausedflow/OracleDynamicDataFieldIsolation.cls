@IsTest private class OracleDynamicDataFieldIsolation {
 @IsTest static void observe() {
  Schema.SObjectType t = Schema.getGlobalDescribe().get('DynamicDataCapture');
  Boolean present = t != null && t.getDescribe().fields.getMap().containsKey('PausedFlowInterviewId');
  System.assert(false, 'FIELD|DynamicDataCapture.PausedFlowInterviewId|' + present);
 }
}
