@IsTest private class G2M1862InsideRunasAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'}; return G2MenuSupport.names([SELECT Name FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE]);}
@IsTest static void observe(){List<String> outp=new List<String>();

User person=G2MenuSupport.subject('Standard User');
System.runAs(person){outp.add(readValue()); G2MenuSupport.grant(person); outp.add(readValue());}
System.runAs(person){outp.add(readValue());}

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
