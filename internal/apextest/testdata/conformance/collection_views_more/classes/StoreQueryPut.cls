@IsTest private class StoreQueryPut {
    @IsTest static void none() {
        Map<String,Account> a=new Map<String,Account>();
        String observed;
        try {
            a.put('x',[SELECT Id FROM Account WHERE Id = null]);
            observed='read=' + (a.get('x').Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void control() {
        Map<String,Account> a=new Map<String,Account>();
        insert new List<Account>{new Account(Name='row')};
        String observed;
        try {
            a.put('x',[SELECT Id FROM Account]);
            observed='read=' + (a.get('x').Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void two() {
        Map<String,Account> a=new Map<String,Account>();
        insert new List<Account>{new Account(Name='row'),new Account(Name='row')};
        String observed;
        try {
            a.put('x',[SELECT Id FROM Account]);
            observed='read=' + (a.get('x').Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
