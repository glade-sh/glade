@IsTest
private class RopeT {
    @IsTest
    static void ropeField() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeField().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeField().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeField().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeField().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeField().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeField());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeProperty() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeProperty().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeProperty().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeProperty().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeProperty().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeProperty().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeProperty());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeFull() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeFull().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeFull().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeFull().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeFull().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeFull().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeFull());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropePropertyFull() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopePropertyFull().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopePropertyFull().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopePropertyFull().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopePropertyFull().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopePropertyFull().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopePropertyFull());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropePrivate() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopePrivate().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopePrivate().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopePrivate().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopePrivate().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopePrivate().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopePrivate());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeProtected() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeProtected().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeProtected().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeProtected().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeProtected().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeProtected().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeProtected());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeStatic() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeStatic().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeStatic().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeStatic().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeStatic().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeStatic().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeStatic());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeGetter() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeGetter().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeGetter().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeGetter().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeGetter().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeGetter().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeGetter());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeText() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeText().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeText().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeText().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeText().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeText().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeText());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeOtherCase() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeOtherCase().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeOtherCase().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeOtherCase().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeOtherCase().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeOtherCase().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeOtherCase());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeMethod() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeMethod().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeMethod().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeMethod().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeMethod().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeMethod().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeMethod());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropePlain() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopePlain().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopePlain().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopePlain().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopePlain().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopePlain().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopePlain());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeMiddle() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeMiddle().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeMiddle().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeMiddle().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeMiddle().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeMiddle().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeMiddle());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeLast() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeLast().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ntieLower: ' + new RopeLast().tieLower();
        } catch (Exception e) {
            rows += '\ntieLower: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic field: ' + new RopeLast().tieStaticField();
        } catch (Exception e) {
            rows += '\nstatic field: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\ninner class: ' + new RopeLast().tieInner();
        } catch (Exception e) {
            rows += '\ninner class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nvirtual: ' + new RopeLast().tieVirtual();
        } catch (Exception e) {
            rows += '\nvirtual: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nstatic method: ' + Rope.tieStatic();
        } catch (Exception e) {
            rows += '\nstatic method: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            rows += '\nnested class: ' + new Rope.Helper().tie(new RopeLast());
        } catch (Exception e) {
            rows += '\nnested class: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ropeConcrete() {
        String rows = 'ROWS';
        try {
            rows += '\ntie: ' + new RopeConcrete().tie();
        } catch (Exception e) {
            rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
}
