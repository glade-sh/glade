@IsTest private class StoreQuerySet {
    @IsTest static void none() {
        List<Account> a=new List<Account>{null};
        String observed;
        try {
            a.set(0,[SELECT Id FROM Account WHERE Id = null]);
            observed='read=' + (a[0].Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void control() {
        List<Account> a=new List<Account>{null};
        insert new List<Account>{new Account(Name='row')};
        String observed;
        try {
            a.set(0,[SELECT Id FROM Account]);
            observed='read=' + (a[0].Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void two() {
        List<Account> a=new List<Account>{null};
        insert new List<Account>{new Account(Name='row'),new Account(Name='row')};
        String observed;
        try {
            a.set(0,[SELECT Id FROM Account]);
            observed='read=' + (a[0].Id!=null);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
