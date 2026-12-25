@IsTest
private class OneCoalesceT {
    @IsTest static void coalesce() {
        List<String> lines = new List<String>();
        try { OneRun.add((OneSource.shy ?? new OneSource()).told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } lines.add('coalesceShy: ' + OneRun.trail + 'asked ' + OneSource.asked); OneRun.trail = ''; OneSource.asked = 0;
        try { OneRun.add((OneSource.none ?? new OneSource()).told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } lines.add('coalesceNone: ' + OneRun.trail + 'asked ' + OneSource.asked); OneRun.trail = ''; OneSource.asked = 0;
        try { OneRun.add((OneSource.good ?? OneSource.none).told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } lines.add('coalesceGood: ' + OneRun.trail + 'asked ' + OneSource.asked);
        System.assert(false, 'ROWS\n' + String.join(lines, '\n'));
    }
}
