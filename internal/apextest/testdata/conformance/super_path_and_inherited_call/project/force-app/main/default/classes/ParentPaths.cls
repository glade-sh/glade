public class ParentPaths {
    public class Box {
        public String label;
        public Integer count = 0;
        public Box(String text) { label = text; }
        public String contents() { return label + count; }
    }
    public virtual class Base {
        public Box box = new Box('base');
        public virtual void change() {}
        public String first() { return box.contents(); }
    }
    public virtual class Middle extends Base {
        public Box box = new Box('middle');
        public String second() { return box.contents(); }
    }
    public class Leaf extends Middle {
        public override void change() {
            super.box.label = 'changed';
            super.box.count += 2;
            super.box.count++;
        }
        public String readParent() { return super.box.contents(); }
    }
    public static String throughBase() {
        Leaf item = new Leaf();
        Base parentView = item;
        parentView.change();
        return item.first() + ',' + item.second() + ',' + item.readParent();
    }
    public static String direct() {
        Leaf item = new Leaf();
        item.change();
        return item.first() + ',' + item.second() + ',' + item.readParent();
    }
}
