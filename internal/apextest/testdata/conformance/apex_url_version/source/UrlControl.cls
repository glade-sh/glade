@IsTest private class UrlControl { @IsTest static void probe() { Boolean b=URL.getSalesforceBaseUrl()!=null; System.assert(false, 'URL_OBS|'+b); } }
