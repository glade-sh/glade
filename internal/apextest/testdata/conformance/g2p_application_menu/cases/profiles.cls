@IsTest private class G2M1859ProfilesAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'}; return G2MenuSupport.names([SELECT Name FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE]);}
@IsTest static void observe(){List<String> outp=new List<String>();

for(String profileName : new List<String>{'Standard User','G2 Menu Full','System Administrator','Chatter Free User'}) {
  try {
    User person=G2MenuSupport.subject(profileName);
    System.runAs(person){outp.add(profileName+'='+readValue());}
  } catch(Exception e) {outp.add(profileName+'='+e.getTypeName()+': '+e.getMessage());}
}

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
