trigger CaseContactSelection on Case (before insert) {
    for (Case incoming : Trigger.new) {
        ContactSelection.Result selection = ContactSelection.source.forContact(incoming.ContactId);
        ContactSelection.beforeGuard = new Map<String, Object>{
            'wrapperPresent' => selection != null,
            'contactMatches' => selection.contactId == incoming.ContactId,
            'eligible' => selection.eligible
        };
        if (selection.eligible == false) {
            incoming.addError(ContactSelection.usePaddedLabel
                ? System.Label.Contact_Selection_Padded : System.Label.Contact_Selection_Rejected);
        }
    }
}
