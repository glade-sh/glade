@IsTest
public class SheetOldBridge {
    public static String forward(List<SObject> items) {
        return SheetOpenWriter.saveRows(items);
    }
    public static SObject build() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Bridge');
        item.put('LetterheadHeader', 'Headline');
        item.clear();
        item.put('Name', 'New bridge');
        return item.clone(false, true, false, false);
    }
}
