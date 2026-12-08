@IsTest private class G2M1855GroupedAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'};
List<String> outp = new List<String>();
for(AggregateResult ar : [SELECT Type,COUNT(Name) total FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE GROUP BY Type]) {
    outp.add(String.valueOf(ar.get('Type'))+'='+String.valueOf(ar.get('total')));
}
outp.sort(); return outp.isEmpty() ? '-' : String.join(outp,',');
}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
