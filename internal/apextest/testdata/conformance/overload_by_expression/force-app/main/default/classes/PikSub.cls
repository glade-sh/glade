public class PikSub extends PikBase {
    public override PikBase made() {
        return this;
    }
    public override Object anything() {
        return this;
    }
    public override Account record() {
        return null;
    }
    public override SObject row() {
        return null;
    }
    public String ofThisInSub() {
        return PikSelf.f(this);
    }
    public String ofSuperMade() {
        return PikSelf.f(super.made());
    }
    public String ofSuperAnything() {
        return PikSelf.f(super.anything());
    }
    public String ofSuperRecord() {
        return PikAll.f(super.record());
    }
    public String ofSuperRow() {
        return PikAll.f(super.row());
    }
    public String ofThisKept() {
        return PikSelf.f(this.kept);
    }
    public String ofThisCast() {
        return PikSelf.f((PikBase) this);
    }
}
