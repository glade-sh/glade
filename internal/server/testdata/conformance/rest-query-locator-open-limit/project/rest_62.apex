List<String> results = new List<String>();
String baseUrl = URL.getOrgDomainUrl().toExternalForm();
String query = 'SELECT Id FROM Account WHERE Name LIKE \'Cursor Seed %\' ORDER BY Id';
String path = '/services/data/v62.0/query?q=' + EncodingUtil.urlEncode(query, 'UTF-8');
Http http = new Http();
String oldest;
Set<String> opened = new Set<String>();
for (Integer i = 0; i < 34; i++) {
    HttpRequest req = new HttpRequest();
    req.setEndpoint(baseUrl + path);
    req.setMethod('GET');
    req.setHeader('Authorization', 'Bearer ' + UserInfo.getSessionId());
    req.setHeader('Sforce-Query-Options', 'batchSize=200');
    HttpResponse res = http.send(req);
    System.assertEquals(200, res.getStatusCode(), 'open');
    Map<String,Object> page = (Map<String,Object>)JSON.deserializeUntyped(res.getBody());
    String nextPage = (String)page.get('nextRecordsUrl');
    System.assertNotEquals(null, nextPage, 'continuation required');
    opened.add(nextPage);
    if (i == 0) oldest = nextPage;
}
results.add('distinct=' + opened.size());
for (String continuation : new List<String>{oldest, '/services/data/v62.0/query/bogus'}) {
    HttpRequest req = new HttpRequest();
    req.setEndpoint(baseUrl + continuation);
    req.setMethod('GET');
    req.setHeader('Authorization', 'Bearer ' + UserInfo.getSessionId());
    HttpResponse res = http.send(req);
    results.add('status=' + res.getStatusCode());
    if (res.getStatusCode() == 200) {
        Map<String,Object> page = (Map<String,Object>)JSON.deserializeUntyped(res.getBody());
        results.add('done=' + page.get('done'));
        results.add('records=' + ((List<Object>)page.get('records')).size());
    } else {
        Map<String,Object> err = (Map<String,Object>)((List<Object>)JSON.deserializeUntyped(res.getBody()))[0];
        results.add((String)err.get('errorCode'));
        results.add((String)err.get('message'));
        results.add(JSON.serialize(err.get('extendedErrorDetails')));
    }
}
System.assert(false, 'OBS|' + String.join(results, '|'));
