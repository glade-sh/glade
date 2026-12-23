@IsTest
private class PaperMixedProbe {
    static SObject cleared() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Initial sheet');
        item.put('LetterheadHeader', 'Banner');
        item.clear();
        item.put('Name', 'Revised sheet');
        return item;
    }
    @IsTest
    static void relayedShallow() {
        System.assertEquals('Internal Salesforce Error (1709832719) (1709832719)',
            PaperBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, false, false, false) }));
    }
    @IsTest
    static void relayedDeep() {
        System.assertEquals('Internal Salesforce Error (1709832719) (1709832719)',
            PaperBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, true, false, false) }));
    }
    @IsTest
    static void factoryDeep() {
        System.assertEquals('Internal Salesforce Error (1709832719) (1709832719)',
            PaperWriter.saveRows(new List<SObject>{ cleared(), PaperBridge.build('EnhancedLetterhead') }));
    }
    @IsTest
    static void otherObject() {
        System.assertEquals('Internal Salesforce Error (1709832719) (1709832719)',
            PaperWriter.saveRows(new List<SObject>{ cleared(), cleared().clone(false, false, false, false), PaperBridge.build('Account') }));
    }
}
