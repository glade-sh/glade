public class ElmSet {
    public static Map<String,Object> visit(Set<String> values) {
        List<String> visited = new List<String>();
        String errorType;
        try {
            for (String value : values) {
                visited.add(value);
                values.add('sprig');
            }
        } catch (Exception e) {
            errorType = e.getTypeName()+':'+e.getMessage();
        }
        List<String> members = new List<String>(values);
        members.sort();
        return new Map<String,Object>{'visited'=>visited,'members'=>members,'error'=>errorType};
    }

    public static Map<String,Object> aliasVisit(Boolean copy) {
        Set<String> original = new Set<String>{'bough'};
        Set<String> other = copy ? new Set<String>(original) : original;
        Map<String,Object> result = visit(other);
        List<String> caller = new List<String>(original);
        caller.sort();
        result.put('caller',caller);
        return result;
    }
}
