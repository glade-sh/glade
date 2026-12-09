@IsTest private class G2M1852CountBindsAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){String wanted='G2MenuBeta'; Map<String,Object> args = new Map<String,Object>{'nameKey'=>wanted}; return String.valueOf(Database.countQueryWithBinds('SELECT COUNT() FROM AppMenuItem WHERE Name=:nameKey',args,AccessLevel.SYSTEM_MODE));}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
