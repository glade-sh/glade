@IsTest private class VersionProbef21ea82e0c85 {
    @IsTest static void probe() {

String r;final Map<String,Account> a=new Map<String,Account>{'k'=>new Account(NumberOfEmployees=1)};a.get('missing').NumberOfEmployees++;r=String.valueOf(a.get('missing').NumberOfEmployees);System.assert(false,'C126_RESULT|C166PF_129|'+JSON.serialize(new Map<String,Object>{'value'=>r}));
    }
}
