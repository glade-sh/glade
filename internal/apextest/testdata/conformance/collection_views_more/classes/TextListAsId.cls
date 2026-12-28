@IsTest private class TextListAsId {
    @IsTest static void validRead() {
        List<String> src=new List<String>{String.valueOf(UserInfo.getUserId())};
        String phase='assign';
        String observed;
        try {
            List<Id> v=src;
            phase='get';
            Object member=v.get(0);
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get(0).to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void badRead() {
        List<String> src=new List<String>{'wrong'};
        String phase='assign';
        String observed;
        try {
            List<Id> v=src;
            phase='get';
            Object member=v.get(0);
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get(0).to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void assignInvalid() {
        List<String> src=new List<String>{'wrong'};
        String observed;
        try {
            List<Id> v=src;
            observed='size='+v.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void directInvalid() {
        List<String> src=new List<String>{'wrong'};
        String observed;
        try {
            List<Id> v=src;
            observed='short='+(v.get(0).to15()==null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void typeOfInvalid() {
        List<String> src=new List<String>{'wrong'};
        String observed;
        try {
            List<Id> v=src;
            observed='Id='+((Object)v.get(0) instanceof Id);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void absentRead() {
        List<String> src=new List<String>{null};
        String phase='assign';
        String observed;
        try {
            List<Id> v=src;
            phase='get';
            Object member=v.get(0);
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void controlRead() {
        List<Id> src=new List<Id>{UserInfo.getUserId()};
        String phase='assign';
        String observed;
        try {
            List<Id> v=src;
            phase='get';
            Object member=v.get(0);
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get(0).to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
