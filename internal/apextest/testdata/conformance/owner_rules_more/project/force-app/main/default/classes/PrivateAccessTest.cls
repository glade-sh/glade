@IsTest private with sharing class PrivateAccessTest {
    static String check(String key){
        OwnerLab.setup(key=='external');
        Opportunity opp=new Opportunity(Name='Sample',OwnerId=OwnerLab.who('unshared').Id,StageName='Prospecting',CloseDate=Date.today());
        insert as system opp;
        Id target=opp.Id;
        String result='';
        System.runAs(OwnerLab.who(key)){
            result+=String.valueOf(Schema.sObjectType.Opportunity.isAccessible());
            try{result+='|default='+[SELECT Id FROM Opportunity WHERE Id=:target].size();}catch(Exception e){result+='|default='+e.getTypeName();}
            try{result+='|system='+[SELECT Id FROM Opportunity WHERE Id=:target WITH SYSTEM_MODE].size();}catch(Exception e){result+='|system='+e.getTypeName();}
            try{result+='|user='+[SELECT Id FROM Opportunity WHERE Id=:target WITH USER_MODE].size();}catch(Exception e){result+='|user='+e.getTypeName();}
        }
        return result;
    }
    @IsTest static void community(){System.assert(false,check('external'));}
    @IsTest static void standard(){System.assert(false,check('outside'));}
    @IsTest static void control(){System.assertEquals('true|default=1|system=1|user=1',check('unshared'));}
}
