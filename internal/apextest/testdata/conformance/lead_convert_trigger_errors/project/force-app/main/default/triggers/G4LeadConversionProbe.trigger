trigger G4LeadConversionProbe on Lead (after update) {
    for (Lead row : Trigger.new) {
        if (row.LastName.startsWith('Same')) {
            row.LastName.addError('g4 last name blocked');
            row.LastName.addError('g4 second last name blocked');
        } else if (row.LastName.startsWith('Repeat')) {
            row.addError('g4 record blocked');
            row.addError('g4 record again blocked');
        } else if (row.LastName.startsWith('Mix')) {
            row.LastName.addError('g4 last name blocked');
            row.Company.addError('g4 company blocked');
            row.LastName.addError('g4 second last name blocked');
        } else if (row.LastName.startsWith('Record')) {
            row.addError('g4 record blocked');
            row.LastName.addError('g4 last name blocked');
        } else if (row.LastName.startsWith('Reverse')) {
            row.Company.addError('g4 company blocked');
            row.LastName.addError('g4 last name blocked');
        } else if (row.LastName.startsWith('Lead')) {
            row.LastName.addError('g4 last name blocked');
            row.Company.addError('g4 company blocked');
        }
    }
}
