@IsTest private class OracleQueryOptions { @IsTest static void probe(){Database.QueryOptions opts=Database.QueryOptions.builder().withExplicitNamespace(true).build();
        Integer count=Database.queryWithBinds('SELECT Id FROM Account LIMIT 1 SET OPTIONS :opts',
            new Map<String,Object>{'opts'=>opts},AccessLevel.SYSTEM_MODE).size();
        System.assert(false,'QUERY_OPTIONS_ROWS|'+count);} }
