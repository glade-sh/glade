trigger ElmSetTrigger on Account (before insert) {
    for (Account row : Trigger.new) {
        if (row.Name != 'Elm-set-VERSION') continue;
        Set<String> branches = new Set<String>{'bough'};
        List<String> visited = new List<String>();
        String errorType;
        try {
            for (String branch : branches) {
                visited.add(branch);
                branches.add('sprig');
            }
        } catch (Exception e) {
            errorType = e.getTypeName()+':'+e.getMessage();
        }
        List<String> members = new List<String>(branches);
        members.sort();
        row.Description = JSON.serialize(new Map<String,Object>{
            'visited'=>visited, 'members'=>members, 'error'=>errorType});
    }
}
