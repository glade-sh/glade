@IsTest
private class TsgStatTest {
  @IsTest static void staticNull() { System.assert(false, 'OBS|' + TsgCall.s_staticNull()); }
  @IsTest static void staticLit() { System.assert(false, 'OBS|' + TsgCall.s_staticLit()); }
  @IsTest static void otherCase() { System.assert(false, 'OBS|' + TsgCall.s_otherCase()); }
  @IsTest static void forEach() { System.assert(false, 'OBS|' + TsgCall.s_forEach()); }
  @IsTest static void forCount() { System.assert(false, 'OBS|' + TsgCall.s_forCount()); }
  @IsTest static void record() { System.assert(false, 'OBS|' + TsgCall.s_record()); }
  @IsTest static void listVar() { System.assert(false, 'OBS|' + TsgCall.s_listVar()); }
  @IsTest static void mapVar() { System.assert(false, 'OBS|' + TsgCall.s_mapVar()); }
  @IsTest static void autoProp() { System.assert(false, 'OBS|' + TsgCall.s_autoProp()); }
  @IsTest static void calcProp() { System.assert(false, 'OBS|' + TsgCall.s_calcProp()); }
  @IsTest static void param() { System.assert(false, 'OBS|' + TsgCall.s_param()); }
  @IsTest static void ownLocal() { System.assert(false, 'OBS|' + TsgCall.s_ownLocal()); }
  @IsTest static void write() { System.assert(false, 'OBS|' + TsgCall.s_write()); }
  @IsTest static void bind() { System.assert(false, 'OBS|' + TsgCall.s_bind()); }
  @IsTest static void bindDyn() { System.assert(false, 'OBS|' + TsgCall.s_bindDyn()); }
  @IsTest static void bindOnly() { System.assert(false, 'OBS|' + TsgCall.s_bindOnly()); }
  @IsTest static void deep() { System.assert(false, 'OBS|' + TsgCall.s_deep()); }
  @IsTest static void inner() { System.assert(false, 'OBS|' + TsgCall.s_inner()); }
  @IsTest static void staticInit() { System.assert(false, 'OBS|' + TsgCall.s_staticInit()); }
  @IsTest static void instance() { System.assert(false, 'OBS|' + TsgCall.s_instance()); }
  @IsTest static void instProp() { System.assert(false, 'OBS|' + TsgCall.s_instProp()); }
  @IsTest static void instWrite() { System.assert(false, 'OBS|' + TsgCall.s_instWrite()); }
  @IsTest static void callback() { System.assert(false, 'OBS|' + TsgCall.s_callback()); }
  @IsTest static void typeName() { System.assert(false, 'OBS|' + TsgCall.s_typeName()); }
}
