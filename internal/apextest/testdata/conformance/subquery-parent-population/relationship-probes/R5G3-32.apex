Account parent = new Account(Name='R5 probe parent');
insert parent;
Account newer = new Account(Name='R5 probe newer');
insert newer;
Opportunity deal = new Opportunity(Name='R5 probe child', AccountId=parent.Id,
    StageName='Prospecting', CloseDate=Date.today());
insert deal;
Id parentId = parent.Id;
String base = 'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :parentId';
List<String> outcomes = new List<String>();
for (String mode : new List<String>{'USER_MODE', 'SYSTEM_MODE', 'default', 'queryWithBinds USER_MODE'}) {
    update new Opportunity(Id=deal.Id, AccountId=parentId);
    String observed;
    try {
        List<Account> rows;
        if (mode == 'queryWithBinds USER_MODE') {
            rows = Database.queryWithBinds(base, new Map<String,Object>{'parentId'=>parentId}, AccessLevel.USER_MODE);
        } else {
            rows = Database.query(base + (mode == 'default' ? '' : ' WITH ' + mode));
        }
        Opportunity child = rows[0].Opportunities[0];
        try { observed = child.AccountId == parentId ? 'parent' : 'other'; }
        catch (Exception e) { observed = e.getTypeName(); }
        observed += '/map=' + child.getPopulatedFieldsAsMap().containsKey('AccountId');
        update new Opportunity(Id=deal.Id, AccountId=newer.Id);
        child.Name = 'Saved';
        update child;
        Opportunity afterSave = [SELECT AccountId FROM Opportunity WHERE Id=:deal.Id];
        observed += '/save=' + (afterSave.AccountId == parentId ? 'original' : 'newer');
    } catch (Exception e) { observed = 'query ' + e.getTypeName(); }
    outcomes.add(mode + '=' + observed);
}
System.assert(false, 'R5G3-32|' + String.join(outcomes, ' | '));
