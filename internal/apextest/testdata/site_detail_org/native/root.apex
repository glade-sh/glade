Integer rows = [SELECT COUNT() FROM Site];
Site root = [SELECT Id, UrlPathPrefix FROM Site WHERE Name = 'SyntheticRoot'];
List<SiteDetail> details = [SELECT DurableId, SecureUrl, IsRegistrationEnabled FROM SiteDetail WHERE DurableId = :root.Id];
SiteDetail detail = details[0];
String idText = String.valueOf(root.Id);
String scheme = detail.SecureUrl == null ? 'null' : (detail.SecureUrl.startsWith('https://') ? 'https' : 'other');
System.debug('GLADESITE|' + rows + '|' + (root.UrlPathPrefix == null) + '|' + details.size() + '|' + idText.length() + '|' + detail.DurableId.length() + '|' + (idText.substring(0, 15) == detail.DurableId) + '|' + scheme + '|' + detail.IsRegistrationEnabled);
