@IsTest private class ErrorListsTest {
    static void check(String op, SObject row) {
        try {
            insert row;
        } catch (DmlException failure) {
            List<String> fields = failure.getDmlFieldNames(0);
            String answer = '' + fields.size();
            try {
                if (op == 'copy') fields = fields.clone();
                if (op == 'copy' || op == 'clear' || op == 'reread') fields.clear();
                if (op == 'remove') fields.remove(0);
                if (op == 'add') fields.add('Extra');
                if (op == 'set') fields.set(0, 'Extra');
                answer += ' ' + fields.size();
                if (op != 'clear') {
                    List<String> next = failure.getDmlFieldNames(0);
                    answer += ' ' + next.size() + ' ' + (fields === next) + ' ' + next.contains('Extra');
                }
            } catch (Exception e) {
                answer += ' caught ' + e.getTypeName();
            }
            System.assert(false, 'OBS|' + answer);
        }
    }
    @IsTest static void readList() { check('read', new Account()); }
    @IsTest static void clearList() { check('clear', new Account()); }
    @IsTest static void clearOther() { check('clear', new Contact()); }
    @IsTest static void clearCopy() { check('copy', new Account()); }
    @IsTest static void clearAndRead() { check('reread', new Account()); }
    @IsTest static void removeFirst() { check('remove', new Account()); }
    @IsTest static void addItem() { check('add', new Account()); }
    @IsTest static void replaceItem() { check('set', new Account()); }
}
