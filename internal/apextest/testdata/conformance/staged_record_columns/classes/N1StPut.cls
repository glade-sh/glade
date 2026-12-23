@IsTest private class N1StPut {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        SObject bare = Schema.getGlobalDescribe().get(N1StH.T).newSObject(); N1StH.put(bare, 'Payload', 1); N1StH.put(bare, 'Payload', true); N1StH.put(bare, 'Payload', null); N1StH.put(bare, 'Payload', ''); N1StH.put(bare, 'SourceName', 7); N1StH.put(bare, 'SourceName', 'src'); N1StH.put(bare, 'Name', 'nm'); N1StH.put(bare, 'Missing', 'x');
        N1StH.done();
    }
}
