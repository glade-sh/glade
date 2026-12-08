@IsTest private class G5LookupProbe {
    public class Pebble {
        public String label = 'citrine';
    }
    @IsTest static void reserved() {
        List<String> hits = new List<String>();
        for (String namespaceName : new List<String>{'System', 'Schema', 'Database'}) {
            hits.add(namespaceName + '=' + (Type.forName(namespaceName, 'G5LookupProbe.Pebble') != null));
        }
        System.assert(false, 'G5|' + String.join(hits, ','));
    }
    @IsTest static void namedHelper() {
        System.assert(false, 'G5|' + G5LookupHelperProbe.observe('G5LookupProbe.Pebble'));
    }
    @IsTest static void token() {
        Type found = Type.forName('MissingCitrine', 'G5LookupProbe.Pebble');
        String result = 'null';
        if (found != null) {
            result = found.getName();
            try {
                Pebble instance = (Pebble)found.newInstance();
                result += ',newInstance=' + instance.label;
            } catch (Exception failure) {
                result += ',newInstance=' + failure.getTypeName();
            }
        }
        System.assert(false, 'G5|' + result);
    }
}
