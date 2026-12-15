trigger LeadFieldErrors on Lead (before insert) {
    for (Lead row : Trigger.new) {
        if (row.LastName == 'Rejected') {
            row.LastName.addError('Last name rejected');
            row.Company.addError('Company rejected');
        }
    }
}
