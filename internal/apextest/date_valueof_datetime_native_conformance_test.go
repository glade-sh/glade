package apextest

import "testing"

func TestDateValueOfDatetimeAPI5354NativeConformance(t *testing.T) {
	probes := map[string]savedValueProbe{
		"date_valueof": {class: "DateValueOf", source: `@IsTest
private class DateValueOf {
    // G-53-54-06 (Date.valueOf leg): at 54.0 the Datetime converts to a
    // valid Date without the time information.
    @IsTest
    static void probe() {
        Datetime fromString = Datetime.valueOf('2022-06-15 23:45:00');
        Datetime fromParts = Datetime.newInstance(2022, 6, 15, 23, 45, 0);
        Date a = Date.valueOf(fromString);
        Date b = Date.valueOf(fromParts);
        System.assert(false, 'DVO_OBS|fromString=[' + a + ']|fromParts=[' + b + ']');
    }
}
`},
	}
	replaySavedValueProbes(t, "api53_54_changes", probes, len(releaseGateAPIs()))
}
