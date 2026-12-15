@IsTest
public class EmStringTestBad {
    @IsTest static void verify() {
        Map<EmPalette.Hue,Integer> palette = new Map<EmPalette.Hue,Integer>();
        Integer previous = palette.put('RED', 4);
    }
}
