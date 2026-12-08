Contact matched = new Contact(LastName = 'Selection fixture');
insert matched;
ContactSelection.usePaddedLabel = true;
System.debug('OBSERVED|anonymousPaddedLabel|' + JSON.serialize(new Map<String, Object>{
    'label' => System.Label.Contact_Selection_Padded,
    'reject' => ContactSelection.observe(matched.Id, false)
}));
