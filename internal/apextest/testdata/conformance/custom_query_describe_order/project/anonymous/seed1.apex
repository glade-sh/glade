List<Integer> sequence = new List<Integer>{3, 10, 0, 7, 14, 4, 11, 1, 8, 15, 5, 12, 2, 9, 16, 6, 13};
List<RankParent__c> parents = new List<RankParent__c>();
Map<Integer, RankParent__c> byNumber = new Map<Integer, RankParent__c>();
List<RankList__c> settings = new List<RankList__c>();
for (Integer n : sequence) {
    String key = 'Key' + (n < 10 ? '0' : '') + n;
    RankParent__c parent = new RankParent__c(Name=key);
    parents.add(parent);
    byNumber.put(n, parent);
    settings.add(new RankList__c(Name=key));
}
insert parents;
insert settings;
List<RankText__c> textRows = new List<RankText__c>();
for (Integer n : sequence) {
    String key = 'Key' + (n < 10 ? '0' : '') + n;
    Integer b = Math.mod(n * 11, 17);
    String bucket = (b < 14 ? 'Group-' : 'Tail-') + (b < 10 ? '0' : '') + b;
    textRows.add(new RankText__c(Code__c=key, Bucket__c=bucket, Flag__c=Math.mod(n, 2) == 0, Parent__c=byNumber.get(n < 15 ? 0 : 1).Id, Name=n < 3 ? 'Row-duplicate' : (n < 15 ? 'Row-' : 'Tail-') + key));
}
insert textRows;
List<RankAuto__c> autoRows = new List<RankAuto__c>();
for (Integer n : sequence) {
    String key = 'Key' + (n < 10 ? '0' : '') + n;
    Integer b = Math.mod(n * 11, 17);
    String bucket = (b < 14 ? 'Group-' : 'Tail-') + (b < 10 ? '0' : '') + b;
    autoRows.add(new RankAuto__c(Code__c=key, Bucket__c=bucket, Flag__c=Math.mod(n, 2) == 0, Parent__c=byNumber.get(n < 15 ? 0 : 1).Id));
}
insert autoRows;
List<RankIndex__c> indexRows = new List<RankIndex__c>();
for (Integer n : sequence) {
    String key = 'Key' + (n < 10 ? '0' : '') + n;
    Integer b = Math.mod(n * 11, 17);
    String bucket = (b < 14 ? 'Group-' : 'Tail-') + (b < 10 ? '0' : '') + b;
    indexRows.add(new RankIndex__c(Code__c=key, Bucket__c=bucket, Flag__c=Math.mod(n, 2) == 0, Parent__c=byNumber.get(n < 15 ? 0 : 1).Id, Name=n < 3 ? 'Row-duplicate' : (n < 15 ? 'Row-' : 'Tail-') + key, ExternalKey__c=bucket));
}
insert indexRows;
