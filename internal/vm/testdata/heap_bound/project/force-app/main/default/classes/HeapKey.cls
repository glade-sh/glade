public class HeapKey implements Comparable {
    public String name;
    public List<String> trail = new List<String>();
    public static List<String> seenAll = new List<String>();
    public HeapKey(String name) { this.name = name; }
    public Integer compareTo(Object other) {
        trail.add(name);
        seenAll.add(name + '<');
        return name.compareTo(((HeapKey) other).name);
    }
    public Boolean equals(Object other) {
        seenAll.add(name + '=');
        return other instanceof HeapKey && ((HeapKey) other).name == name;
    }
    public Integer hashCode() {
        trail.add('h');
        return name.length();
    }
}
