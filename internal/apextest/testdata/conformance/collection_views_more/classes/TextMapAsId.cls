@IsTest private class TextMapAsId {
    @IsTest static void validRead() {
        Map<String,String> src=new Map<String,String>{'x'=>String.valueOf(UserInfo.getUserId())};
        String phase='assign';
        String observed;
        try {
            Map<String,Id> v=src;
            phase='get';
            Object member=v.get('x');
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get('x').to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void badRead() {
        Map<String,String> src=new Map<String,String>{'x'=>'wrong'};
        String phase='assign';
        String observed;
        try {
            Map<String,Id> v=src;
            phase='get';
            Object member=v.get('x');
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get('x').to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void assignInvalid() {
        Map<String,String> src=new Map<String,String>{'x'=>'wrong'};
        String observed;
        try {
            Map<String,Id> v=src;
            observed='size='+v.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void directInvalid() {
        Map<String,String> src=new Map<String,String>{'x'=>'wrong'};
        String observed;
        try {
            Map<String,Id> v=src;
            observed='short='+(v.get('x').to15()==null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void typeOfInvalid() {
        Map<String,String> src=new Map<String,String>{'x'=>'wrong'};
        String observed;
        try {
            Map<String,Id> v=src;
            observed='Id='+((Object)v.get('x') instanceof Id);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void absentRead() {
        Map<String,String> src=new Map<String,String>{'x'=>null};
        String phase='assign';
        String observed;
        try {
            Map<String,Id> v=src;
            phase='get';
            Object member=v.get('x');
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void controlRead() {
        Map<String,Id> src=new Map<String,Id>{'x'=>UserInfo.getUserId()};
        String phase='assign';
        String observed;
        try {
            Map<String,Id> v=src;
            phase='get';
            Object member=v.get('x');
            phase='instance';
            String detail='null='+(member==null)+'|Id='+(member instanceof Id)+'|String='+(member instanceof String);
            phase='to15';
            detail+='|short='+(v.get('x').to15()==String.valueOf(UserInfo.getUserId()).substring(0,15));
            observed=detail;
        } catch(Exception e) {
            observed=phase+'|'+e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
