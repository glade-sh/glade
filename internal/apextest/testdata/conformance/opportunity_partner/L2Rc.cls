@IsTest
private class L2Rc {
    static List<String> out = new List<String>();
    static void show(String parent) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(parent);
        if (t == null) { out.add(parent + '=missing'); return; }
        List<String> r = new List<String>();
        for (Schema.ChildRelationship c : t.getDescribe().getChildRelationships()) {
            String k = String.valueOf(c.getChildSObject());
            if (k == 'WorkPlan' || k == 'ProcessException') r.add(k + '.' + c.getField() + ':' + c.getRelationshipName() + ',cascade=' + c.isCascadeDelete() + ',restrict=' + c.isRestrictedDelete());
        }
        r.sort(); out.add(parent + '=' + String.join(r, ' '));
    }
    @IsTest static void children() {
        for (String p : new List<String>{'CreditMemo', 'Invoice', 'Order', 'OrderItem', 'Payment', 'PaymentAuthorization', 'PaymentGateway', 'Refund', 'ReturnOrder', 'MessagingSession', 'WorkOrder', 'WorkOrderLineItem', 'Case', 'WorkPlanTemplate'}) show(p);
        System.assert(false, String.join(out, '\n'));
    }
}
