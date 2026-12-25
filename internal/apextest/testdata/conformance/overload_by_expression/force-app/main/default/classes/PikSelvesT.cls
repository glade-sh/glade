@IsTest
private class PikSelvesT {
    @IsTest
    static void selves() {
        PikSub filled = new PikSub();
        filled.kept = filled;
        PikFace face = filled;
        String rows = 'ROWS';
        rows += '\nofThis: ' + new PikBase().ofThis();
        rows += '\nofThis on a subclass: ' + new PikSub().ofThis();
        rows += '\nthis in the subclass: ' + new PikSub().ofThisInSub();
        rows += '\n(PikBase) this: ' + new PikSub().ofThisCast();
        rows += '\nthis.made() on a subclass: ' + new PikSub().ofThisMade();
        rows += '\nmade() on a subclass: ' + new PikSub().ofMade();
        rows += '\nfield kept: ' + filled.ofKept();
        rows += '\nthis.kept in the subclass: ' + filled.ofThisKept();
        rows += '\nsuper.made(): ' + new PikSub().ofSuperMade();
        rows += '\nsuper.anything(): ' + new PikSub().ofSuperAnything();
        rows += '\nsuper.record(): ' + new PikSub().ofSuperRecord();
        rows += '\nsuper.row(): ' + new PikSub().ofSuperRow();
        rows += '\nsub: ' + PikSelf.f(filled);
        rows += '\nsub.made(): ' + PikSelf.f(filled.made());
        rows += '\nsub.anything(): ' + PikSelf.f(filled.anything());
        rows += '\nface: ' + PikSelf.f(face);
        rows += '\nface.made(): ' + PikSelf.f(face.made());
        rows += '\nnew PikSub(): ' + PikSelf.f(new PikSub());
        rows += '\n(PikFace) sub: ' + PikSelf.f((PikFace) filled);
        rows += '\nsub.record(): ' + PikAll.f(filled.record());
        rows += '\nsub.row(): ' + PikAll.f(filled.row());
        rows += '\nType.newInstance: ' + PikSelf.f(Type.forName('PikSub').newInstance());
        System.assert(false, rows);
    }
}
