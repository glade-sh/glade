Savepoint sp=Database.setSavepoint();
Map<String,Object> observed=new Map<String,Object>();
try {
 ContentAsset asset=new ContentAsset(DeveloperName='IndependentDmlProbe', MasterLabel='Independent DML Probe'); insert asset;
 observed.put('insert','inserted'); observed.put('filteredCount',[SELECT count() FROM ContentAsset WHERE Id=:asset.Id]); observed.put('unfilteredCount',[SELECT count() FROM ContentAsset]);
} catch(Exception e) {observed.put('insert',e.getTypeName()+':'+e.getMessage());}
System.debug('OBSERVED|'+EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(observed)))); Database.rollback(sp);
