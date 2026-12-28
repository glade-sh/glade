public without sharing class SaveWatch {
    public static String events = '';
    public static Boolean reject = false;
    public static String report(Integer statements, Integer rows) {
        return events + ' dml ' + (Limits.getDmlStatements()-statements) + ' rows ' + (Limits.getDmlRows()-rows);
    }
    public static String parents(Integer n, Boolean shared) {
        List<Account> parents = new List<Account>();
        for (Integer i=0; i<n; i++) parents.add(new Account(Name='parent'));
        insert parents;
        List<Contact> children = new List<Contact>();
        for (Integer i=0; i<n; i++) children.add(new Contact(LastName='mark', AccountId=parents[shared ? 0 : i].Id));
        events = '';
        Integer statements = Limits.getDmlStatements(), rows = Limits.getDmlRows();
        insert children;
        Integer marked = 0;
        for (Account a : [SELECT Description FROM Account WHERE Id IN :parents]) if (a.Description == 'marked') marked++;
        return '\nparents' + n + shared + ': ' + report(statements,rows) +
            ' marked ' + marked;
    }
    public static String parcel() {
        ParcelItem item = new ParcelItem(), child = new ParcelItem(), entry = new ParcelItem();
        item.label = 'old'; child.label = 'old'; entry.label = 'old';
        ParcelBox box = new ParcelBox();
        box.child = child;
        List<ParcelItem> items = new List<ParcelItem>{entry};
        Flow.Interview i = Flow.Interview.createInterview('SendParcel',new Map<String,Object>{
            'item'=>item,'box'=>box,'items'=>items});
        i.start();
        ParcelItem x = (ParcelItem)i.getVariableValue('item');
        ParcelBox b = (ParcelBox)i.getVariableValue('box');
        List<ParcelItem> xs = (List<ParcelItem>)i.getVariableValue('items');
        return '\nparcel: ' + ChangeParcel.trace + ' original ' + item.label + '/' + child.label + '/' + entry.label +
            ' output ' + x.label + '/' + b.child.label + '/' + xs[0].label +
            ' same ' + (item === x) + '/' + (box === b) + '/' + (entry === xs[0]);
    }
}
