@IsTest private class DeleteListTest {
    // p and q are parents, a one child of p, b one child of q, A and B as many as fill the list.
    // d repeats the record before it, m is a record of another object.
    static void go(String obj, String shape, Integer n, Boolean atomic, Boolean typed) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(obj);
        SObject p = t.newSObject(), q = t.newSObject(); p.put('Name', 'p'); q.put('Name', 'q'); insert new List<SObject>{ p, q };
        Integer groups = 0, singles = 0;
        for (String c : shape.split('')) if (c == 'A' || c == 'B') groups++; else singles++;
        List<SObject> rows = typed ? (List<SObject>) Type.forName('List<' + obj + '>').newInstance() : new List<SObject>(); List<SObject> kids = new List<SObject>();
        for (String c : shape.split('')) {
            if (c == 'p') { rows.add(p); continue; }
            if (c == 'q') { rows.add(q); continue; }
            if (c == 'd') { rows.add(rows[rows.size() - 1]); continue; }
            if (c == 'm') { SObject o = new Plain__c(Name = 'm' + rows.size()); insert o; rows.add(o); continue; }
            for (Integer i = 0; i < (c == 'A' || c == 'B' ? (n - singles) / groups : 1); i++) { SObject k = t.newSObject(); k.put('Name', 'k' + rows.size()); k.put('Parent__c', c.toLowerCase() == 'a' ? p.Id : q.Id); rows.add(k); kids.add(k); }
        }
        insert kids;
        String o = '';
        Test.startTest();
        if (atomic) {
            try { delete rows; o = 'ok'; } catch (Exception e) { o = e.getTypeName(); if (e instanceof DmlException) o += ' ' + e.getNumDml() + ' index ' + e.getDmlIndex(0) + ' ' + e.getDmlType(0); }
        } else {
            String last = ''; Integer count = 0;
            for (Database.DeleteResult r : Database.delete(rows, false)) { String x = r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()); if (x == last) count++; else { if (count > 0) o += last + ' x' + count + ', '; last = x; count = 1; } }
            o += last + ' x' + count;
        }
        Test.stopTest();
        Set<String> left = new Set<String>(); Integer kidsLeft = 0;
        for (SObject r : Database.query('SELECT Name FROM ' + obj)) { String x = (String) r.get('Name'); if (x == 'p' || x == 'q') left.add(x); else kidsLeft++; }
        List<String> names = new List<String>(left); names.sort();
        System.assert(false, 'OBS ' + o + ' | left ' + names + ' kids ' + kidsLeft + ' logs ' + [SELECT COUNT() FROM Log__c] + ' plain ' + [SELECT COUNT() FROM Plain__c]);
    }
    @IsTest static void node_pA_3_some_untyped() { go('Node__c', 'pA', 3, false, false); }
    @IsTest static void node_pA_3_some_typed() { go('Node__c', 'pA', 3, false, true); }
    @IsTest static void node_pA_3_all_untyped() { go('Node__c', 'pA', 3, true, false); }
    @IsTest static void node_pA_3_all_typed() { go('Node__c', 'pA', 3, true, true); }
    @IsTest static void node_pA_201_some_untyped() { go('Node__c', 'pA', 201, false, false); }
    @IsTest static void node_pA_201_all_untyped() { go('Node__c', 'pA', 201, true, false); }
    @IsTest static void node_Ap_3_some_untyped() { go('Node__c', 'Ap', 3, false, false); }
    @IsTest static void node_Ap_3_some_typed() { go('Node__c', 'Ap', 3, false, true); }
    @IsTest static void node_Ap_3_all_untyped() { go('Node__c', 'Ap', 3, true, false); }
    @IsTest static void node_Ap_3_all_typed() { go('Node__c', 'Ap', 3, true, true); }
    @IsTest static void node_Ap_201_some_untyped() { go('Node__c', 'Ap', 201, false, false); }
    @IsTest static void node_Ap_201_all_untyped() { go('Node__c', 'Ap', 201, true, false); }
    @IsTest static void node_ApA_3_some_untyped() { go('Node__c', 'ApA', 3, false, false); }
    @IsTest static void node_ApA_3_some_typed() { go('Node__c', 'ApA', 3, false, true); }
    @IsTest static void node_ApA_3_all_untyped() { go('Node__c', 'ApA', 3, true, false); }
    @IsTest static void node_ApA_3_all_typed() { go('Node__c', 'ApA', 3, true, true); }
    @IsTest static void node_ApA_201_some_untyped() { go('Node__c', 'ApA', 201, false, false); }
    @IsTest static void node_ApA_201_all_untyped() { go('Node__c', 'ApA', 201, true, false); }
    @IsTest static void node_pAqB_4_some_untyped() { go('Node__c', 'pAqB', 4, false, false); }
    @IsTest static void node_pAqB_4_some_typed() { go('Node__c', 'pAqB', 4, false, true); }
    @IsTest static void node_pAqB_4_all_untyped() { go('Node__c', 'pAqB', 4, true, false); }
    @IsTest static void node_pAqB_4_all_typed() { go('Node__c', 'pAqB', 4, true, true); }
    @IsTest static void node_pAqB_201_some_untyped() { go('Node__c', 'pAqB', 201, false, false); }
    @IsTest static void node_pAqB_201_all_untyped() { go('Node__c', 'pAqB', 201, true, false); }
    @IsTest static void node_ApqB_4_some_untyped() { go('Node__c', 'ApqB', 4, false, false); }
    @IsTest static void node_ApqB_4_some_typed() { go('Node__c', 'ApqB', 4, false, true); }
    @IsTest static void node_ApqB_4_all_untyped() { go('Node__c', 'ApqB', 4, true, false); }
    @IsTest static void node_ApqB_4_all_typed() { go('Node__c', 'ApqB', 4, true, true); }
    @IsTest static void node_ApqB_201_some_untyped() { go('Node__c', 'ApqB', 201, false, false); }
    @IsTest static void node_ApqB_201_all_untyped() { go('Node__c', 'ApqB', 201, true, false); }
    @IsTest static void node_pqAB_4_some_untyped() { go('Node__c', 'pqAB', 4, false, false); }
    @IsTest static void node_pqAB_4_some_typed() { go('Node__c', 'pqAB', 4, false, true); }
    @IsTest static void node_pqAB_4_all_untyped() { go('Node__c', 'pqAB', 4, true, false); }
    @IsTest static void node_pqAB_4_all_typed() { go('Node__c', 'pqAB', 4, true, true); }
    @IsTest static void node_pqAB_201_some_untyped() { go('Node__c', 'pqAB', 201, false, false); }
    @IsTest static void node_pqAB_201_all_untyped() { go('Node__c', 'pqAB', 201, true, false); }
    @IsTest static void node_apabqb_6_some_untyped() { go('Node__c', 'apabqb', 6, false, false); }
    @IsTest static void node_apabqb_6_some_typed() { go('Node__c', 'apabqb', 6, false, true); }
    @IsTest static void node_apabqb_6_all_untyped() { go('Node__c', 'apabqb', 6, true, false); }
    @IsTest static void node_apabqb_6_all_typed() { go('Node__c', 'apabqb', 6, true, true); }
    @IsTest static void node_aa_2_some_untyped() { go('Node__c', 'aa', 2, false, false); }
    @IsTest static void node_aa_2_some_typed() { go('Node__c', 'aa', 2, false, true); }
    @IsTest static void node_aa_2_all_untyped() { go('Node__c', 'aa', 2, true, false); }
    @IsTest static void node_aa_2_all_typed() { go('Node__c', 'aa', 2, true, true); }
    @IsTest static void node_ada_3_some_untyped() { go('Node__c', 'ada', 3, false, false); }
    @IsTest static void node_ada_3_some_typed() { go('Node__c', 'ada', 3, false, true); }
    @IsTest static void node_ada_3_all_untyped() { go('Node__c', 'ada', 3, true, false); }
    @IsTest static void node_ada_3_all_typed() { go('Node__c', 'ada', 3, true, true); }
    @IsTest static void node_pd_2_some_untyped() { go('Node__c', 'pd', 2, false, false); }
    @IsTest static void node_pd_2_some_typed() { go('Node__c', 'pd', 2, false, true); }
    @IsTest static void node_pd_2_all_untyped() { go('Node__c', 'pd', 2, true, false); }
    @IsTest static void node_pd_2_all_typed() { go('Node__c', 'pd', 2, true, true); }
    @IsTest static void node_apd_3_some_untyped() { go('Node__c', 'apd', 3, false, false); }
    @IsTest static void node_apd_3_some_typed() { go('Node__c', 'apd', 3, false, true); }
    @IsTest static void node_apd_3_all_untyped() { go('Node__c', 'apd', 3, true, false); }
    @IsTest static void node_apd_3_all_typed() { go('Node__c', 'apd', 3, true, true); }
    @IsTest static void node_amp_3_some_untyped() { go('Node__c', 'amp', 3, false, false); }
    @IsTest static void node_amp_3_all_untyped() { go('Node__c', 'amp', 3, true, false); }
    @IsTest static void node_pma_3_some_untyped() { go('Node__c', 'pma', 3, false, false); }
    @IsTest static void node_pma_3_all_untyped() { go('Node__c', 'pma', 3, true, false); }
    @IsTest static void node_mam_3_some_untyped() { go('Node__c', 'mam', 3, false, false); }
    @IsTest static void node_mam_3_all_untyped() { go('Node__c', 'mam', 3, true, false); }
    @IsTest static void rest_pA_3_some_untyped() { go('Rest__c', 'pA', 3, false, false); }
    @IsTest static void rest_pA_3_some_typed() { go('Rest__c', 'pA', 3, false, true); }
    @IsTest static void rest_pA_3_all_untyped() { go('Rest__c', 'pA', 3, true, false); }
    @IsTest static void rest_pA_3_all_typed() { go('Rest__c', 'pA', 3, true, true); }
    @IsTest static void rest_pA_201_some_untyped() { go('Rest__c', 'pA', 201, false, false); }
    @IsTest static void rest_pA_201_all_untyped() { go('Rest__c', 'pA', 201, true, false); }
    @IsTest static void rest_Ap_3_some_untyped() { go('Rest__c', 'Ap', 3, false, false); }
    @IsTest static void rest_Ap_3_some_typed() { go('Rest__c', 'Ap', 3, false, true); }
    @IsTest static void rest_Ap_3_all_untyped() { go('Rest__c', 'Ap', 3, true, false); }
    @IsTest static void rest_Ap_3_all_typed() { go('Rest__c', 'Ap', 3, true, true); }
    @IsTest static void rest_Ap_201_some_untyped() { go('Rest__c', 'Ap', 201, false, false); }
    @IsTest static void rest_Ap_201_all_untyped() { go('Rest__c', 'Ap', 201, true, false); }
    @IsTest static void rest_ApA_3_some_untyped() { go('Rest__c', 'ApA', 3, false, false); }
    @IsTest static void rest_ApA_3_some_typed() { go('Rest__c', 'ApA', 3, false, true); }
    @IsTest static void rest_ApA_3_all_untyped() { go('Rest__c', 'ApA', 3, true, false); }
    @IsTest static void rest_ApA_3_all_typed() { go('Rest__c', 'ApA', 3, true, true); }
    @IsTest static void rest_ApA_201_some_untyped() { go('Rest__c', 'ApA', 201, false, false); }
    @IsTest static void rest_ApA_201_all_untyped() { go('Rest__c', 'ApA', 201, true, false); }
    @IsTest static void rest_pAqB_4_some_untyped() { go('Rest__c', 'pAqB', 4, false, false); }
    @IsTest static void rest_pAqB_4_some_typed() { go('Rest__c', 'pAqB', 4, false, true); }
    @IsTest static void rest_pAqB_4_all_untyped() { go('Rest__c', 'pAqB', 4, true, false); }
    @IsTest static void rest_pAqB_4_all_typed() { go('Rest__c', 'pAqB', 4, true, true); }
    @IsTest static void rest_pAqB_201_some_untyped() { go('Rest__c', 'pAqB', 201, false, false); }
    @IsTest static void rest_pAqB_201_all_untyped() { go('Rest__c', 'pAqB', 201, true, false); }
    @IsTest static void rest_ApqB_4_some_untyped() { go('Rest__c', 'ApqB', 4, false, false); }
    @IsTest static void rest_ApqB_4_some_typed() { go('Rest__c', 'ApqB', 4, false, true); }
    @IsTest static void rest_ApqB_4_all_untyped() { go('Rest__c', 'ApqB', 4, true, false); }
    @IsTest static void rest_ApqB_4_all_typed() { go('Rest__c', 'ApqB', 4, true, true); }
    @IsTest static void rest_ApqB_201_some_untyped() { go('Rest__c', 'ApqB', 201, false, false); }
    @IsTest static void rest_ApqB_201_all_untyped() { go('Rest__c', 'ApqB', 201, true, false); }
    @IsTest static void rest_pqAB_4_some_untyped() { go('Rest__c', 'pqAB', 4, false, false); }
    @IsTest static void rest_pqAB_4_some_typed() { go('Rest__c', 'pqAB', 4, false, true); }
    @IsTest static void rest_pqAB_4_all_untyped() { go('Rest__c', 'pqAB', 4, true, false); }
    @IsTest static void rest_pqAB_4_all_typed() { go('Rest__c', 'pqAB', 4, true, true); }
    @IsTest static void rest_pqAB_201_some_untyped() { go('Rest__c', 'pqAB', 201, false, false); }
    @IsTest static void rest_pqAB_201_all_untyped() { go('Rest__c', 'pqAB', 201, true, false); }
    @IsTest static void rest_apabqb_6_some_untyped() { go('Rest__c', 'apabqb', 6, false, false); }
    @IsTest static void rest_apabqb_6_some_typed() { go('Rest__c', 'apabqb', 6, false, true); }
    @IsTest static void rest_apabqb_6_all_untyped() { go('Rest__c', 'apabqb', 6, true, false); }
    @IsTest static void rest_apabqb_6_all_typed() { go('Rest__c', 'apabqb', 6, true, true); }
    @IsTest static void rest_aa_2_some_untyped() { go('Rest__c', 'aa', 2, false, false); }
    @IsTest static void rest_aa_2_some_typed() { go('Rest__c', 'aa', 2, false, true); }
    @IsTest static void rest_aa_2_all_untyped() { go('Rest__c', 'aa', 2, true, false); }
    @IsTest static void rest_aa_2_all_typed() { go('Rest__c', 'aa', 2, true, true); }
    @IsTest static void rest_ada_3_some_untyped() { go('Rest__c', 'ada', 3, false, false); }
    @IsTest static void rest_ada_3_some_typed() { go('Rest__c', 'ada', 3, false, true); }
    @IsTest static void rest_ada_3_all_untyped() { go('Rest__c', 'ada', 3, true, false); }
    @IsTest static void rest_ada_3_all_typed() { go('Rest__c', 'ada', 3, true, true); }
    @IsTest static void rest_pd_2_some_untyped() { go('Rest__c', 'pd', 2, false, false); }
    @IsTest static void rest_pd_2_some_typed() { go('Rest__c', 'pd', 2, false, true); }
    @IsTest static void rest_pd_2_all_untyped() { go('Rest__c', 'pd', 2, true, false); }
    @IsTest static void rest_pd_2_all_typed() { go('Rest__c', 'pd', 2, true, true); }
    @IsTest static void rest_apd_3_some_untyped() { go('Rest__c', 'apd', 3, false, false); }
    @IsTest static void rest_apd_3_some_typed() { go('Rest__c', 'apd', 3, false, true); }
    @IsTest static void rest_apd_3_all_untyped() { go('Rest__c', 'apd', 3, true, false); }
    @IsTest static void rest_apd_3_all_typed() { go('Rest__c', 'apd', 3, true, true); }
    @IsTest static void rest_amp_3_some_untyped() { go('Rest__c', 'amp', 3, false, false); }
    @IsTest static void rest_amp_3_all_untyped() { go('Rest__c', 'amp', 3, true, false); }
    @IsTest static void rest_pma_3_some_untyped() { go('Rest__c', 'pma', 3, false, false); }
    @IsTest static void rest_pma_3_all_untyped() { go('Rest__c', 'pma', 3, true, false); }
    @IsTest static void rest_mam_3_some_untyped() { go('Rest__c', 'mam', 3, false, false); }
    @IsTest static void rest_mam_3_all_untyped() { go('Rest__c', 'mam', 3, true, false); }
}
