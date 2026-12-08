@IsTest private class G2M1854UnfilteredCountAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){
List<AppMenuItem> allRows = [SELECT Name FROM AppMenuItem WITH SYSTEM_MODE];
Integer n = [SELECT COUNT() FROM AppMenuItem WITH SYSTEM_MODE];
return String.valueOf(n)+'/'+String.valueOf(allRows.size())+'/'+G2MenuSupport.names(allRows);
}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
