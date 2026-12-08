@IsTest private class UrlProbe {  @IsTest static void probe() { String v=String.valueOf(URL.getSalesforceBaseUrl()); System.assert(false, 'URL_OBS|'+v); } }
