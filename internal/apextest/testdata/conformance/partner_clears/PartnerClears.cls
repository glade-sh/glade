@IsTest private class PartnerClears {
    @IsTest static void clear() {
        List<Account> rows = new List<Account>();
        for (Integer i=0;i<5;i++) rows.add(new Account(Name='Row'+i));
        insert rows;
        Account stale = [SELECT Id,IsPartner FROM Account WHERE Name='Row0' LIMIT 1];
        for (Integer i=0;i<4;i++) rows[i].IsPartner=true;
        update rows;
        Account fresh = [SELECT Id,IsPartner FROM Account WHERE Name='Row1' LIMIT 1];
        System.assertEquals(true,fresh.IsPartner);
        stale.put('IsPartner',false);
        fresh.IsPartner=false;
        Account partial = new Account(Id=rows[2].Id,IsPartner=false);
        rows[3].IsPartner=false;
        rows[4].IsPartner=false;
        update new List<Account>{stale,fresh,partial,rows[3],rows[4]};
        List<String> replies = new List<String>();
        for(Account a : [SELECT Name,IsPartner FROM Account WHERE Id IN :rows ORDER BY Name]) replies.add(String.valueOf(a.IsPartner));
        System.assert(false,String.join(replies,';'));
    }
}
