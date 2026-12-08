@IsTest private class MemoShape62Test {
@IsTest static void wideDeny() {
String obs='saved';
try { insert new Account(Name='3', Industry='Technology', Description='3', GateMemoDenied__c='3'); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
@IsTest static void wideAllow() {
String obs='saved';
try { insert new Account(Name='3', Industry='Technology', Description='3', GateMemoAllowed__c='3'); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
@IsTest static void narrowDeny() {
String obs='saved';
try { insert new Account(Name='3', GateMemoDenied__c='3'); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
@IsTest static void threeDeny() {
String obs='saved';
try { insert new Account(Name='3', Description='3', GateMemoDenied__c='3'); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
@IsTest static void standardFields() {
String obs='saved';
try { insert new Account(Name='3', Industry='Technology', Description='3'); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
@IsTest static void nullDeny() {
String obs='saved';
try { insert new Account(Name='3', Industry='Technology', Description='3', GateMemoDenied__c=null); } catch (DmlException e) { obs=e.getTypeName()+'|'+e.getMessage(); }
System.assert(false, 'OBS|'+obs);
}
}