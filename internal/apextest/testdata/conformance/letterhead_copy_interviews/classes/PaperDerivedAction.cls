public inherited sharing class PaperDerivedAction {
    @InvocableMethod(label='Copy a sheet')
    public static void copySheet() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Start');
        item.put('LetterheadHeader', 'Banner');
        item.clear();
        item.put('Name', 'After clear');
        List<SObject> copies = new List<SObject>{ item }.deepClone(false, false, false);
    }
}
