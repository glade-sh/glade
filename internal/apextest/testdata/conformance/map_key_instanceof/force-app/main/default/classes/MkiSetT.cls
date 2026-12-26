@IsTest
private class MkiSetT {
    enum MkiColor { RED, GREEN }

    @IsTest
    static void run() {
        String out = 'ROWS\n';
        String k0 = 'a';
        Object o1 = new Set<String>{ k0 };
        String s1 = 'Set String>Object full: is=' + (o1 instanceof Set<Object>);
        try {
            Set<Object> c1 = (Set<Object>) o1;
            s1 += ' cast=ok';
            try { s1 += ' contains=' + c1.contains(k0) + ' size=' + c1.size(); } catch (Exception e) { s1 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s1 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s1 + '\n';
        Object o2 = new Set<String>();
        String s2 = 'Set String>Object empty: is=' + (o2 instanceof Set<Object>);
        try {
            Set<Object> c2 = (Set<Object>) o2;
            s2 += ' cast=ok';
            try { s2 += ' contains=' + c2.contains(k0) + ' size=' + c2.size(); } catch (Exception e) { s2 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s2 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s2 + '\n';
        Integer k1 = 1;
        Object o3 = new Set<Integer>{ k1 };
        String s3 = 'Set Integer>Object full: is=' + (o3 instanceof Set<Object>);
        try {
            Set<Object> c3 = (Set<Object>) o3;
            s3 += ' cast=ok';
            try { s3 += ' contains=' + c3.contains(k1) + ' size=' + c3.size(); } catch (Exception e) { s3 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s3 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s3 + '\n';
        Object o4 = new Set<Integer>();
        String s4 = 'Set Integer>Object empty: is=' + (o4 instanceof Set<Object>);
        try {
            Set<Object> c4 = (Set<Object>) o4;
            s4 += ' cast=ok';
            try { s4 += ' contains=' + c4.contains(k1) + ' size=' + c4.size(); } catch (Exception e) { s4 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s4 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s4 + '\n';
        Id k2 = UserInfo.getUserId();
        Object o5 = new Set<Id>{ k2 };
        String s5 = 'Set Id>Object full: is=' + (o5 instanceof Set<Object>);
        try {
            Set<Object> c5 = (Set<Object>) o5;
            s5 += ' cast=ok';
            try { s5 += ' contains=' + c5.contains(k2) + ' size=' + c5.size(); } catch (Exception e) { s5 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s5 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s5 + '\n';
        Object o6 = new Set<Id>();
        String s6 = 'Set Id>Object empty: is=' + (o6 instanceof Set<Object>);
        try {
            Set<Object> c6 = (Set<Object>) o6;
            s6 += ' cast=ok';
            try { s6 += ' contains=' + c6.contains(k2) + ' size=' + c6.size(); } catch (Exception e) { s6 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s6 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s6 + '\n';
        Long k3 = 1L;
        Object o7 = new Set<Long>{ k3 };
        String s7 = 'Set Long>Object full: is=' + (o7 instanceof Set<Object>);
        try {
            Set<Object> c7 = (Set<Object>) o7;
            s7 += ' cast=ok';
            try { s7 += ' contains=' + c7.contains(k3) + ' size=' + c7.size(); } catch (Exception e) { s7 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s7 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s7 + '\n';
        Object o8 = new Set<Long>();
        String s8 = 'Set Long>Object empty: is=' + (o8 instanceof Set<Object>);
        try {
            Set<Object> c8 = (Set<Object>) o8;
            s8 += ' cast=ok';
            try { s8 += ' contains=' + c8.contains(k3) + ' size=' + c8.size(); } catch (Exception e) { s8 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s8 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s8 + '\n';
        Integer k4 = 1;
        Object o9 = new Set<Integer>{ k4 };
        String s9 = 'Set Integer>Long full: is=' + (o9 instanceof Set<Long>);
        try {
            Set<Long> c9 = (Set<Long>) o9;
            s9 += ' cast=ok';
            try { s9 += ' contains=' + c9.contains(k4) + ' size=' + c9.size(); } catch (Exception e) { s9 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s9 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s9 + '\n';
        Object o10 = new Set<Integer>();
        String s10 = 'Set Integer>Long empty: is=' + (o10 instanceof Set<Long>);
        try {
            Set<Long> c10 = (Set<Long>) o10;
            s10 += ' cast=ok';
            try { s10 += ' contains=' + c10.contains(k4) + ' size=' + c10.size(); } catch (Exception e) { s10 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s10 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s10 + '\n';
        Id k5 = UserInfo.getUserId();
        Object o11 = new Set<Id>{ k5 };
        String s11 = 'Set Id>String full: is=' + (o11 instanceof Set<String>);
        try {
            Set<String> c11 = (Set<String>) o11;
            s11 += ' cast=ok';
            try { s11 += ' contains=' + c11.contains(k5) + ' size=' + c11.size(); } catch (Exception e) { s11 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s11 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s11 + '\n';
        Object o12 = new Set<Id>();
        String s12 = 'Set Id>String empty: is=' + (o12 instanceof Set<String>);
        try {
            Set<String> c12 = (Set<String>) o12;
            s12 += ' cast=ok';
            try { s12 += ' contains=' + c12.contains(k5) + ' size=' + c12.size(); } catch (Exception e) { s12 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s12 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s12 + '\n';
        String k6 = 'a';
        Object o13 = new Set<String>{ k6 };
        String s13 = 'Set String>Id full: is=' + (o13 instanceof Set<Id>);
        try {
            Set<Id> c13 = (Set<Id>) o13;
            s13 += ' cast=ok';
            try { s13 += ' contains=' + c13.contains(k6) + ' size=' + c13.size(); } catch (Exception e) { s13 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s13 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s13 + '\n';
        Object o14 = new Set<String>();
        String s14 = 'Set String>Id empty: is=' + (o14 instanceof Set<Id>);
        try {
            Set<Id> c14 = (Set<Id>) o14;
            s14 += ' cast=ok';
            try { s14 += ' contains=' + c14.contains(k6) + ' size=' + c14.size(); } catch (Exception e) { s14 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s14 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s14 + '\n';
        MkiColor k7 = MkiColor.RED;
        Object o15 = new Set<MkiColor>{ k7 };
        String s15 = 'Set MkiColor>Object full: is=' + (o15 instanceof Set<Object>);
        try {
            Set<Object> c15 = (Set<Object>) o15;
            s15 += ' cast=ok';
            try { s15 += ' contains=' + c15.contains(k7) + ' size=' + c15.size(); } catch (Exception e) { s15 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s15 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s15 + '\n';
        Object o16 = new Set<MkiColor>();
        String s16 = 'Set MkiColor>Object empty: is=' + (o16 instanceof Set<Object>);
        try {
            Set<Object> c16 = (Set<Object>) o16;
            s16 += ' cast=ok';
            try { s16 += ' contains=' + c16.contains(k7) + ' size=' + c16.size(); } catch (Exception e) { s16 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s16 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s16 + '\n';
        Account k8 = new Account(Name = 'a');
        Object o17 = new Set<Account>{ k8 };
        String s17 = 'Set Account>SObject full: is=' + (o17 instanceof Set<SObject>);
        try {
            Set<SObject> c17 = (Set<SObject>) o17;
            s17 += ' cast=ok';
            try { s17 += ' contains=' + c17.contains(k8) + ' size=' + c17.size(); } catch (Exception e) { s17 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s17 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s17 + '\n';
        Object o18 = new Set<Account>();
        String s18 = 'Set Account>SObject empty: is=' + (o18 instanceof Set<SObject>);
        try {
            Set<SObject> c18 = (Set<SObject>) o18;
            s18 += ' cast=ok';
            try { s18 += ' contains=' + c18.contains(k8) + ' size=' + c18.size(); } catch (Exception e) { s18 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s18 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s18 + '\n';
        System.assert(false, out);
    }
}
