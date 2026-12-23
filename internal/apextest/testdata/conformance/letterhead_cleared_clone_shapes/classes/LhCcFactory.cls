@IsTest
public class LhCcFactory {
    public static SObject clearedCopy() {
        SObject original = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        original.put('Name', 'Factory sheet');
        original.put('LetterheadHeader', 'Sample header');
        SObject copy = original.clone(false, false, false, false);
        copy.clear();
        copy.put('Name', 'Factory copy');
        return copy;
    }
}
