@IsTest
private class MkiMapT {
    enum MkiColor { RED, GREEN }

    @IsTest
    static void run() {
        String out = 'ROWS\n';
        String k0 = 'a';
        Object o1 = new Map<String, Object>{ k0 => 'v' };
        String s1 = 'Map String>Object full: is=' + (o1 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c1 = (Map<Object, Object>) o1;
            s1 += ' cast=ok';
            try { s1 += ' get=' + c1.get(k0) + ' size=' + c1.size(); } catch (Exception e) { s1 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s1 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s1 + '\n';
        Object o2 = new Map<String, Object>();
        String s2 = 'Map String>Object empty: is=' + (o2 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c2 = (Map<Object, Object>) o2;
            s2 += ' cast=ok';
            try { s2 += ' get=' + c2.get(k0) + ' size=' + c2.size(); } catch (Exception e) { s2 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s2 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s2 + '\n';
        Integer k1 = 1;
        Object o3 = new Map<Integer, Object>{ k1 => 'v' };
        String s3 = 'Map Integer>Object full: is=' + (o3 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c3 = (Map<Object, Object>) o3;
            s3 += ' cast=ok';
            try { s3 += ' get=' + c3.get(k1) + ' size=' + c3.size(); } catch (Exception e) { s3 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s3 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s3 + '\n';
        Object o4 = new Map<Integer, Object>();
        String s4 = 'Map Integer>Object empty: is=' + (o4 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c4 = (Map<Object, Object>) o4;
            s4 += ' cast=ok';
            try { s4 += ' get=' + c4.get(k1) + ' size=' + c4.size(); } catch (Exception e) { s4 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s4 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s4 + '\n';
        Id k2 = UserInfo.getUserId();
        Object o5 = new Map<Id, Object>{ k2 => 'v' };
        String s5 = 'Map Id>Object full: is=' + (o5 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c5 = (Map<Object, Object>) o5;
            s5 += ' cast=ok';
            try { s5 += ' get=' + c5.get(k2) + ' size=' + c5.size(); } catch (Exception e) { s5 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s5 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s5 + '\n';
        Object o6 = new Map<Id, Object>();
        String s6 = 'Map Id>Object empty: is=' + (o6 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c6 = (Map<Object, Object>) o6;
            s6 += ' cast=ok';
            try { s6 += ' get=' + c6.get(k2) + ' size=' + c6.size(); } catch (Exception e) { s6 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s6 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s6 + '\n';
        Long k3 = 1L;
        Object o7 = new Map<Long, Object>{ k3 => 'v' };
        String s7 = 'Map Long>Object full: is=' + (o7 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c7 = (Map<Object, Object>) o7;
            s7 += ' cast=ok';
            try { s7 += ' get=' + c7.get(k3) + ' size=' + c7.size(); } catch (Exception e) { s7 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s7 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s7 + '\n';
        Object o8 = new Map<Long, Object>();
        String s8 = 'Map Long>Object empty: is=' + (o8 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c8 = (Map<Object, Object>) o8;
            s8 += ' cast=ok';
            try { s8 += ' get=' + c8.get(k3) + ' size=' + c8.size(); } catch (Exception e) { s8 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s8 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s8 + '\n';
        Integer k4 = 1;
        Object o9 = new Map<Integer, Object>{ k4 => 'v' };
        String s9 = 'Map Integer>Long full: is=' + (o9 instanceof Map<Long, Object>);
        try {
            Map<Long, Object> c9 = (Map<Long, Object>) o9;
            s9 += ' cast=ok';
            try { s9 += ' get=' + c9.get(k4) + ' size=' + c9.size(); } catch (Exception e) { s9 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s9 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s9 + '\n';
        Object o10 = new Map<Integer, Object>();
        String s10 = 'Map Integer>Long empty: is=' + (o10 instanceof Map<Long, Object>);
        try {
            Map<Long, Object> c10 = (Map<Long, Object>) o10;
            s10 += ' cast=ok';
            try { s10 += ' get=' + c10.get(k4) + ' size=' + c10.size(); } catch (Exception e) { s10 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s10 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s10 + '\n';
        Id k5 = UserInfo.getUserId();
        Object o11 = new Map<Id, Object>{ k5 => 'v' };
        String s11 = 'Map Id>String full: is=' + (o11 instanceof Map<String, Object>);
        try {
            Map<String, Object> c11 = (Map<String, Object>) o11;
            s11 += ' cast=ok';
            try { s11 += ' get=' + c11.get(k5) + ' size=' + c11.size(); } catch (Exception e) { s11 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s11 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s11 + '\n';
        Object o12 = new Map<Id, Object>();
        String s12 = 'Map Id>String empty: is=' + (o12 instanceof Map<String, Object>);
        try {
            Map<String, Object> c12 = (Map<String, Object>) o12;
            s12 += ' cast=ok';
            try { s12 += ' get=' + c12.get(k5) + ' size=' + c12.size(); } catch (Exception e) { s12 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s12 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s12 + '\n';
        String k6 = 'a';
        Object o13 = new Map<String, Object>{ k6 => 'v' };
        String s13 = 'Map String>Id full: is=' + (o13 instanceof Map<Id, Object>);
        try {
            Map<Id, Object> c13 = (Map<Id, Object>) o13;
            s13 += ' cast=ok';
            try { s13 += ' get=' + c13.get(k6) + ' size=' + c13.size(); } catch (Exception e) { s13 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s13 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s13 + '\n';
        Object o14 = new Map<String, Object>();
        String s14 = 'Map String>Id empty: is=' + (o14 instanceof Map<Id, Object>);
        try {
            Map<Id, Object> c14 = (Map<Id, Object>) o14;
            s14 += ' cast=ok';
            try { s14 += ' get=' + c14.get(k6) + ' size=' + c14.size(); } catch (Exception e) { s14 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s14 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s14 + '\n';
        MkiColor k7 = MkiColor.RED;
        Object o15 = new Map<MkiColor, Object>{ k7 => 'v' };
        String s15 = 'Map MkiColor>Object full: is=' + (o15 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c15 = (Map<Object, Object>) o15;
            s15 += ' cast=ok';
            try { s15 += ' get=' + c15.get(k7) + ' size=' + c15.size(); } catch (Exception e) { s15 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s15 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s15 + '\n';
        Object o16 = new Map<MkiColor, Object>();
        String s16 = 'Map MkiColor>Object empty: is=' + (o16 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c16 = (Map<Object, Object>) o16;
            s16 += ' cast=ok';
            try { s16 += ' get=' + c16.get(k7) + ' size=' + c16.size(); } catch (Exception e) { s16 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s16 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s16 + '\n';
        Account k8 = new Account(Name = 'a');
        Object o17 = new Map<Account, Object>{ k8 => 'v' };
        String s17 = 'Map Account>SObject full: is=' + (o17 instanceof Map<SObject, Object>);
        try {
            Map<SObject, Object> c17 = (Map<SObject, Object>) o17;
            s17 += ' cast=ok';
            try { s17 += ' get=' + c17.get(k8) + ' size=' + c17.size(); } catch (Exception e) { s17 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s17 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s17 + '\n';
        Object o18 = new Map<Account, Object>();
        String s18 = 'Map Account>SObject empty: is=' + (o18 instanceof Map<SObject, Object>);
        try {
            Map<SObject, Object> c18 = (Map<SObject, Object>) o18;
            s18 += ' cast=ok';
            try { s18 += ' get=' + c18.get(k8) + ' size=' + c18.size(); } catch (Exception e) { s18 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s18 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s18 + '\n';
        Object o19 = new Map<String, Integer>{ 'a' => 1 };
        String s19 = 'Map String,Integer>Object,Object full: is=' + (o19 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c19 = (Map<Object, Object>) o19;
            s19 += ' cast=ok';
            try { s19 += ' get=' + c19.get('a') + ' size=' + c19.size(); } catch (Exception e) { s19 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s19 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s19 + '\n';
        Object o20 = new Map<String, Integer>();
        String s20 = 'Map String,Integer>Object,Object empty: is=' + (o20 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c20 = (Map<Object, Object>) o20;
            s20 += ' cast=ok';
            try { s20 += ' get=' + c20.get('a') + ' size=' + c20.size(); } catch (Exception e) { s20 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s20 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s20 + '\n';
        Object o21 = JSON.deserializeUntyped('{"a":1}');
        String s21 = 'untyped as Map<Object,Object>: is=' + (o21 instanceof Map<Object, Object>);
        try {
            Map<Object, Object> c21 = (Map<Object, Object>) o21;
            s21 += ' cast=ok';
            try { s21 += ' get=' + c21.get('a') + ' size=' + c21.size(); } catch (Exception e) { s21 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s21 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s21 + '\n';
        Object o22 = JSON.deserializeUntyped('{"a":1}');
        String s22 = 'untyped as Map<String,Object>: is=' + (o22 instanceof Map<String, Object>);
        try {
            Map<String, Object> c22 = (Map<String, Object>) o22;
            s22 += ' cast=ok';
            try { s22 += ' get=' + c22.get('a') + ' size=' + c22.size(); } catch (Exception e) { s22 += ' get ' + e.getTypeName() + ': ' + e.getMessage(); }
        } catch (Exception e) { s22 += ' cast ' + e.getTypeName() + ': ' + e.getMessage(); }
        out += s22 + '\n';
        System.assert(false, out);
    }
}
