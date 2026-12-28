@IsTest private class ReferenceOrder {
    static void look(String step, Boolean clear) {
        List<Schema.SObjectType> targets = Contact.AccountId.getDescribe().getReferenceTo();
        Integer before = targets.size();
        if (clear) targets.clear();
        System.assert(false, step + ' ' + before + ' to ' + targets.size());
    }
    @IsTest static void zRead() { look('last by name',false); }
    @IsTest static void mEdit() { look('middle by name',true); }
    @IsTest static void aRead() { look('first by name',false); }
}
