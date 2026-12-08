@IsTest private class SetupFlags {
 @TestSetup static void record(){
    String outcome=FlagRoutes.observe('context',false);
    insert new Account(Name='Context observed',Description=outcome);
 }
 @IsTest static void context(){

    Account saved=[SELECT Description FROM Account WHERE Name='Context observed' LIMIT 1];
    System.assert(false,'OBS|'+saved.Description);
 }
}
