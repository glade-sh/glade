@IsTest
public class EmStringTestGood {
    @IsTest static void verify() {
        Map<EmPalette.Hue,Integer> palette = new Map<EmPalette.Hue,Integer>();
        Integer previous = palette.put(EmPalette.Hue.RED, 4);
    }
}
