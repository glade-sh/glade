@IsTest
public class LhSheetFactory {
    public static SObject makeSheet() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Factory sheet');
        return item;
    }
}
