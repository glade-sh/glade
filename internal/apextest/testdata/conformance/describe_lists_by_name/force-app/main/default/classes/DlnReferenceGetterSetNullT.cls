@IsTest
private class DlnReferenceGetterSetNullT {
    @IsTest
    static void referenceToGetterSetNull() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Contact.AccountId.getDescribe();
        List<Schema.SObjectType> l = d.getReferenceTo();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getReferenceTo() === d.getReferenceTo()) + ', by name and by getter ' + (d.referenceTo === d.getReferenceTo());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.SObjectType> again = d.referenceTo;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getReferenceTo();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Contact.AccountId.getDescribe().referenceTo;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Contact.AccountId.getDescribe().getReferenceTo();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
}
