public class PaperAction {
    public static String variant;
    @InvocableMethod(label='Copy a sheet')
    public static void copySheet() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        if (variant != 'noWrites') {
            item.put('Name', 'Start');
            item.put('LetterheadHeader', 'Banner');
        }
        if (variant == 'clearShallow') {
            item = item.clone(false, false, false, false);
        }
        item.clear();
        item.put('Name', 'After clear');

        if (variant == 'explicitNull') {
            item.put('LetterheadHeader', null);
        } else if (variant == 'resetNull') {
            item.put('LetterheadHeader', 'Another');
            item.put('LetterheadHeader', null);
        }
        if (variant == 'twoRows') {
            List<SObject> two = new List<SObject>{ item, item }.deepClone(false, false, false);
        } else if (variant == 'manyRows') {
            List<SObject> many = new List<SObject>{ item, item, item, item }.deepClone(false, false, false);
        } else if (variant == 'mixedRows') {
            List<SObject> mixed = new List<SObject>{ new Account(Name='Card'), item }.deepClone(false, false, false);
        } else if (variant == 'typedRows') {
            List<EnhancedLetterhead> typed = new List<EnhancedLetterhead>{ (EnhancedLetterhead)item }.deepClone(false, false, false);
        } else if (variant == 'defaultFlags') {
            List<SObject> defaults = new List<SObject>{ item }.deepClone();
        } else if (variant == 'preserveAll') {
            List<SObject> preserved = new List<SObject>{ item }.deepClone(true, true, true);
        } else if (variant == 'oneHelper') {
            PaperCopy.copyRows(new List<SObject>{ item });
        } else if (variant == 'twoHelpers') {
            PaperRelay.forward(new List<SObject>{ item });
        } else {
            List<SObject> copies = new List<SObject>{ item }.deepClone(false, false, false);
        }
    }
}
