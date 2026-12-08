@IsTest private class G2M1848InlineListsAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){
List<AppMenuItem> wide = [SELECT Id,Name,Label,Type,ApplicationId FROM AppMenuItem WITH SYSTEM_MODE];
List<AppMenuItem> narrow = [SELECT Name,Label,Type FROM AppMenuItem WITH SYSTEM_MODE];
List<AppMenuItem> filtered = [SELECT Name,Label,Type FROM AppMenuItem WHERE Type != 'ConnectedApplication' WITH SYSTEM_MODE];
return G2MenuSupport.names(wide)+'/'+G2MenuSupport.names(narrow)+'/'+G2MenuSupport.names(filtered);
}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
