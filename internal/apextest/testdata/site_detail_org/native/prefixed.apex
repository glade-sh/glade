Site s = [SELECT Id, UrlPathPrefix FROM Site WHERE Name = 'SyntheticPrefixed'];
SiteDetail detail = [SELECT DurableId, SecureUrl FROM SiteDetail WHERE DurableId = :s.Id];
String path = detail.SecureUrl == null ? 'null' : (detail.SecureUrl.endsWith('/prefixed') ? 'path' : (detail.SecureUrl.endsWith('/prefixed/') ? 'slash' : 'other'));
System.debug('GLADEPREFIX|' + (s.UrlPathPrefix == 'prefixed') + '|' + path);
