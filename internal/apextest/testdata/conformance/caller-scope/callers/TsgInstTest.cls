@IsTest
private class TsgInstTest {
  @IsTest static void staticNull() { System.assert(false, 'OBS|' + new TsgCall().i_staticNull()); }
  @IsTest static void staticLit() { System.assert(false, 'OBS|' + new TsgCall().i_staticLit()); }
  @IsTest static void otherCase() { System.assert(false, 'OBS|' + new TsgCall().i_otherCase()); }
  @IsTest static void forEach() { System.assert(false, 'OBS|' + new TsgCall().i_forEach()); }
  @IsTest static void forCount() { System.assert(false, 'OBS|' + new TsgCall().i_forCount()); }
  @IsTest static void record() { System.assert(false, 'OBS|' + new TsgCall().i_record()); }
  @IsTest static void listVar() { System.assert(false, 'OBS|' + new TsgCall().i_listVar()); }
  @IsTest static void mapVar() { System.assert(false, 'OBS|' + new TsgCall().i_mapVar()); }
  @IsTest static void autoProp() { System.assert(false, 'OBS|' + new TsgCall().i_autoProp()); }
  @IsTest static void calcProp() { System.assert(false, 'OBS|' + new TsgCall().i_calcProp()); }
  @IsTest static void param() { System.assert(false, 'OBS|' + new TsgCall().i_param()); }
  @IsTest static void ownLocal() { System.assert(false, 'OBS|' + new TsgCall().i_ownLocal()); }
  @IsTest static void write() { System.assert(false, 'OBS|' + new TsgCall().i_write()); }
  @IsTest static void bind() { System.assert(false, 'OBS|' + new TsgCall().i_bind()); }
  @IsTest static void bindDyn() { System.assert(false, 'OBS|' + new TsgCall().i_bindDyn()); }
  @IsTest static void bindOnly() { System.assert(false, 'OBS|' + new TsgCall().i_bindOnly()); }
  @IsTest static void deep() { System.assert(false, 'OBS|' + new TsgCall().i_deep()); }
  @IsTest static void inner() { System.assert(false, 'OBS|' + new TsgCall().i_inner()); }
  @IsTest static void staticInit() { System.assert(false, 'OBS|' + new TsgCall().i_staticInit()); }
  @IsTest static void instance() { System.assert(false, 'OBS|' + new TsgCall().i_instance()); }
  @IsTest static void instProp() { System.assert(false, 'OBS|' + new TsgCall().i_instProp()); }
  @IsTest static void instWrite() { System.assert(false, 'OBS|' + new TsgCall().i_instWrite()); }
  @IsTest static void callback() { System.assert(false, 'OBS|' + new TsgCall().i_callback()); }
  @IsTest static void typeName() { System.assert(false, 'OBS|' + new TsgCall().i_typeName()); }
}
