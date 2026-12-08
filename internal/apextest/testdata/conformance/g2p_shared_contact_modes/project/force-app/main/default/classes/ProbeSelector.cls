public with sharing class ProbeSelector {
    public static Map<String,Object> observe(Id parentId, Id childId, Id otherId) {
        String q='SELECT Id FROM Contact WHERE AccountId = :parentId';
        Map<String,Object> binds=new Map<String,Object>{'parentId'=>parentId};
        Map<String,Object> row=new Map<String,Object>();
        row.put('query',Database.query(q).size());
        row.put('queryUser',Database.query(q,AccessLevel.USER_MODE).size());
        row.put('querySystem',Database.query(q,AccessLevel.SYSTEM_MODE).size());
        row.put('bindsUser',Database.queryWithBinds(q,binds,AccessLevel.USER_MODE).size());
        row.put('bindsSystem',Database.queryWithBinds(q,binds,AccessLevel.SYSTEM_MODE).size());
        row.put('staticUser',[SELECT Id FROM Contact WHERE AccountId=:parentId WITH USER_MODE].size());
        row.put('staticSystem',[SELECT Id FROM Contact WHERE AccountId=:parentId WITH SYSTEM_MODE].size());
        return row;
    }
}