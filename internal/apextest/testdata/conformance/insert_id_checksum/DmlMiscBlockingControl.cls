public class DmlMiscBlockingControl {
    private static String status(Database.SaveResult result) {
        return result.isSuccess() ? 'success' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    public static String observe() {
        Contact c = new Contact(LastName='Contact');
        WorkOrder w = new WorkOrder(Subject='Order');
        Account a = new Account(Name='Account');
        insert c;
        insert w;
        insert a;
        String cid = String.valueOf(c.Id);
        String wid = String.valueOf(w.Id);
        String aid = String.valueOf(a.Id);
        String cbad = cid.left(15) + (cid.endsWith('AAA') ? 'AAB' : 'AAA');
        String wbad = wid.left(15) + (wid.endsWith('AAA') ? 'AAB' : 'AAA');
        String abad = aid.left(15) + (aid.endsWith('AAA') ? 'AAB' : 'AAA');
        return 'contactValid=' + status(Database.insert(new Contact(Id=cid, LastName='Control'), false))
            + '|workOrderValid=' + status(Database.insert(new WorkOrder(Id=wid, Subject='Control'), false))
            + '|accountValid=' + status(Database.insert(new Account(Id=aid, Name='Control'), false))
            + '|accountWrong=' + status(Database.insert(new Account(Id=abad, Name='Control'), false))
            + '|contactWrong=' + status(Database.insert(new Contact(Id=cbad, LastName='Control'), false))
            + '|workOrderWrong=' + status(Database.insert(new WorkOrder(Id=wbad, Subject='Control'), false));
    }
}
