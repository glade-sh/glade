public class GladeStatusCodeProbe {
    public static List<String> events = new List<String>();
    public static List<String> observe() {
        Account parent = new Account(Name = 'Status code probe');
        insert as system parent;
        Order orderRow = new Order(AccountId = parent.Id, EffectiveDate = Date.today(), Status = 'Draft');
        insert as system orderRow;
        update as system new Order(Id = orderRow.Id, Description = 'Updated');
        Contract contractRow = new Contract(AccountId = parent.Id, StartDate = Date.today(), ContractTerm = 12, Status = 'Draft');
        insert as system contractRow;
        update as system new Contract(Id = contractRow.Id, Description = 'Updated');
        return events;
    }
}
