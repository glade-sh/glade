@IsTest private class G2M1850CountAccessAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){return String.valueOf(Database.countQuery('SELECT COUNT() FROM AppMenuItem WHERE Name=\'G2MenuBeta\'',AccessLevel.SYSTEM_MODE));}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
