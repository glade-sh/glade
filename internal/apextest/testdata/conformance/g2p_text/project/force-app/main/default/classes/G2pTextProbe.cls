public class G2pTextProbe {
    public static List<String> beforeImage;
    public static Map<String, Object> observe() {
        Map<String, Object> result = new Map<String, Object>();
        Account flowRow = new Account(Name='G2pTextFlow', Site='plain');
        insert flowRow;
        result.put('insert.flow', beforeImage);
        flowRow.Site = '  update  ';
        update flowRow;
        result.put('update.padded', beforeImage);
        flowRow.Site = '   ';
        update flowRow;
        result.put('update.blank', beforeImage);

        // A second account bypasses the Flow. Exercise the standard textarea
        // and the custom long-text field on the same working record.
        Integer index = 0;
        for (String value : new List<String>{'plain', '\t', '\t\nalpha\n\t', '\t\r\nalpha\r\n\t', 'a\t\n\tb', 'a\t\r\n\tb'}) {
            Account area = new Account(Name='G2pTextArea', Description=value, G2pTextLong__c=value);
            insert area;
            result.put('insert.' + index, snapshot(area.Id));
            area.Description = 'reset';
            area.G2pTextLong__c = 'reset';
            update area;
            area.Description = value;
            area.G2pTextLong__c = value;
            update area;
            result.put('update.' + index, snapshot(area.Id));
            index++;
        }
        return result;
    }

    private static List<String> snapshot(Id accountId) {
        Account stored = [SELECT Description, G2pTextLong__c FROM Account WHERE Id = :accountId];
        return new List<String>{beforeImage[0], beforeImage[1], stored.Description, stored.G2pTextLong__c};
    }
}
