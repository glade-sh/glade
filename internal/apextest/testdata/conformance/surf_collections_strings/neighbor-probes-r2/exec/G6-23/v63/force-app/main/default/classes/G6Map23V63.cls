public class G6Map23V63 {
    public enum Hue { Copper, Slate }
    public static String run() {
        Map<Hue,Integer> palette = new Map<Hue, Integer>{Hue.values()[0] => 7, Hue.values()[1] => 9};
        Integer previous = palette.put('Copper', 11);
        return 'string=' + previous + '/' + palette.size() + '/' + palette.get(Hue.Copper) + '/' + palette.get(Hue.Slate);
    }
}
