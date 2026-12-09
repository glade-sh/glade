@IsTest private class G2M1858TwoAppsAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'}; return G2MenuSupport.names([SELECT Name FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE]);}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

User both=G2MenuSupport.subject('G2 Menu Full'); System.runAs(both){outp.add(readValue());}
G2MenuSupport.grant(both); System.runAs(both){outp.add(readValue());}

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
