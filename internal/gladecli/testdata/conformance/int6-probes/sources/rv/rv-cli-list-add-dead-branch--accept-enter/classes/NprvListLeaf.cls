public class NprvListLeaf {
    public static Integer invoke() {
        List<Integer> values = new List<Integer>();
        values.add(NprvListArg.value());
        return values.size();
    }
}
