public class EmOtherBad {
    public static void verify() {
        Map<EmPalette.Hue,Integer> palette = new Map<EmPalette.Hue,Integer>();
        Integer previous = palette.put(EmPalette.Shade.RED, 4);
    }
}
