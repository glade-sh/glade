@IsTest private class G2M1849QueryAccessAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){return G2MenuSupport.names(Database.query('SELECT Name FROM AppMenuItem WHERE Name=\'G2MenuBeta\'', AccessLevel.SYSTEM_MODE));}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
