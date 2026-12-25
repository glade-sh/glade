public virtual class PikBase implements PikFace {
    public enum Color { RED, GREEN }
    public PikBase kept;
    public virtual PikBase made() {
        return this;
    }
    public virtual Object anything() {
        return this;
    }
    public virtual Account record() {
        return new Account(Name = 'p');
    }
    public virtual SObject row() {
        return new Account(Name = 'p');
    }
    public String ofThis() {
        return PikSelf.f(this);
    }
    public String ofThisMade() {
        return PikSelf.f(this.made());
    }
    public String ofMade() {
        return PikSelf.f(made());
    }
    public String ofKept() {
        return PikSelf.f(kept);
    }
}
