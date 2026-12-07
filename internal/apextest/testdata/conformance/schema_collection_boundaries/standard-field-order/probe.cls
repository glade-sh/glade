@IsTest private class StandardFieldOrderProbe {
    private static String position(List<String> names, String wanted) {
        for (Integer i=0; i<names.size(); i++) {
            if (names[i].equalsIgnoreCase(wanted)) {
                String before = i == 0 ? '-' : names[i-1].toLowerCase();
                String after = i == names.size()-1 ? '-' : names[i+1].toLowerCase();
                return String.valueOf(i) + ':' + before + ':' + after;
            }
        }
        return 'absent';
    }

    private static String observe(String objectName, String field) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName);
        if (token == null) return 'absent/absent';
        Map<String, Schema.SObjectField> fields = token.getDescribe().fields.getMap();
        List<String> keys = new List<String>();
        for (String name : fields.keySet()) keys.add(name);
        List<String> names = new List<String>();
        for (Schema.SObjectField member : fields.values()) names.add(member.getDescribe().getName());
        return position(keys, field) + '/' + position(names, field);
    }

    @IsTest static void probe() {
        Map<String,String> observations = new Map<String,String>();
        // Observations are inserted from the case table.
        System.assert(false, 'FIELD-ORDER|' + JSON.serialize(observations));
    }
}
