@IsTest private class G2M1855CountFieldAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'};
List<AggregateResult> rows=[SELECT COUNT(Name) total FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE];
return String.valueOf(rows[0].get('total'));
}
@IsTest static void observe(){List<String> outp=new List<String>();

User hidden=G2MenuSupport.subject('Standard User');
User allowed=G2MenuSupport.subject('Standard User');
G2MenuSupport.grant(allowed);
System.runAs(hidden){ outp.add(readValue()); }
System.runAs(allowed){ outp.add(readValue()); }

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
