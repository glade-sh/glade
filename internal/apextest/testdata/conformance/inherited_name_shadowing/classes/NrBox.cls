public class NrBox { public String v; public NrBox(String s) { v = s; } public String get() { return v; } public Integer kind() { return 1; } public NrBox next; public NrBox self() { return this; } }
