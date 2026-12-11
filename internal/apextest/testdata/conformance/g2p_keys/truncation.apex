List<String> outcomes = new List<String>();
for (String key : new List<String>{'four🚀','one🚀Z','abc🚀Z'}) {
    RidgeKey__c seed = new RidgeKey__c(Name='Write',Token__c=key);
    Database.DMLOptions opt = new Database.DMLOptions();
    opt.allowFieldTruncation = true;
    Database.SaveResult res = Database.insert(seed,opt);
    if (!res.isSuccess()) outcomes.add('error:'+res.getErrors()[0].getStatusCode());
    else {
        String s=[SELECT Token__c FROM RidgeKey__c WHERE Id=:seed.Id].Token__c;
        outcomes.add('stored:'+EncodingUtil.convertToHex(Blob.valueOf(s))+':'+s.length());
    }
}
System.assert(false,'RIDGE|' + JSON.serialize(outcomes));
