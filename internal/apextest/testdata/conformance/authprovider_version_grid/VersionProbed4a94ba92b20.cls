@IsTest private class VersionProbed4a94ba92b20 {
    @IsTest static void probe() {
Map<String,String> obs=new Map<String,String>();for(String field:new List<String>{'FlowDefaultAccountId','FlowDefaultProfileId'}){for(String route:new List<String>{'locator','count'}){String q=route=='locator'?'SELECT '+field+' FROM AuthProvider LIMIT 1':'SELECT COUNT() FROM AuthProvider WHERE '+field+' = null';try{if(route=='locator')Database.getQueryLocator(q);else Database.countQuery(q);obs.put(field+'/'+route,'ok');}catch(Exception e){obs.put(field+'/'+route,e.getTypeName()+': '+e.getMessage());}}}System.debug('CAPTURE|'+JSON.serialize(obs));

    }
}
