@IsTest
private class EnterpriseDescribeTest {
    private static void emit(String value) { System.assert(false, 'V060OBS|' + value); }

    @IsTest static void describe() {
        String app, emptyModule, namedModule;
        try { Schema.getAppDescribe('Sales'); app='ok'; } catch(Exception e) { app=e.getTypeName(); }
        try { Schema.getModuleDescribe(); emptyModule='ok'; } catch(Exception e) { emptyModule=e.getTypeName(); }
        try { Schema.getModuleDescribe('Sales'); namedModule='ok'; } catch(Exception e) { namedModule=e.getTypeName(); }
        emit(app+'|'+emptyModule+'|'+namedModule+'|'+Schema.getGlobalDescribe().containsKey('Account'));
    }
}
