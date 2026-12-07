@IsTest
private class ContactSelectionTest {
    @IsTest
    static void compareInserts() {
        Contact matched = new Contact(LastName = 'Selection fixture');
        insert matched;
        Map<String, Object> rows = new Map<String, Object>();
        rows.put('reject', ContactSelection.observe(matched.Id, false));
        rows.put('accept', ContactSelection.observe(matched.Id, true));
        rows.put('rejectAgain', ContactSelection.observe(matched.Id, false));
        rows.put('boundary', ContactSelection.observe(matched.Id, null));
        System.assert(false, 'OBSERVED|compareInserts|' + JSON.serialize(rows));
    }

    @IsTest
    static void comparePaddedLabel() {
        Contact matched = new Contact(LastName = 'Selection fixture');
        insert matched;
        ContactSelection.usePaddedLabel = true;
        Map<String, Object> rows = new Map<String, Object>{
            'label' => System.Label.Contact_Selection_Padded,
            'reject' => ContactSelection.observe(matched.Id, false)
        };
        System.assert(false, 'OBSERVED|comparePaddedLabel|' + JSON.serialize(rows));
    }
}
