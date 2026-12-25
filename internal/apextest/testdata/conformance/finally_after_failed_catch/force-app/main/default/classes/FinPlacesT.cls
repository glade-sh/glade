@IsTest
private class FinPlacesT {
    static List<String> lines = new List<String>();
    static void line(String name) { lines.add(name + ': ' + FinRun.trail); FinRun.trail = ''; }
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void places() {
        try { FinPlaces.inConstructor(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('inConstructor');
        try { FinPlaces.inGetter(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('inGetter');
        try { FinPlaces.inInstance(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('inInstance');
        try { FinPlaces.inPart(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('inPart');
        done();
    }
}
