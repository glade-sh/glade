public virtual class Rope {
    public Integer tie() {
        return Knot.twice(2);
    }
    public Integer tieLower() {
        return knot.twice(2);
    }
    public Integer tieStaticField() {
        return Knot.limitOf;
    }
    public Integer tieInner() {
        return new Knot.Core().seen;
    }
    public virtual Integer tieVirtual() {
        return Knot.twice(2);
    }
    public static Integer tieStatic() {
        return Knot.twice(2);
    }
    public class Helper {
        public Integer tie(Rope r) {
            return Knot.twice(2);
        }
    }
}
