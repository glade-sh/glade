trigger ShadowedField on Account (before insert) {
    String label = 'outer';
    if (Trigger.new[0].Name == 'same') {
        String label = 'inner';
        Trigger.new[0].Description = this.label;
        Trigger.new[0].Phone = label;
    }
    if (Trigger.new[0].Name == 'typed') {
        Integer label = 7;
        String copy = this.label;
        Trigger.new[0].Description = copy;
        Trigger.new[0].Phone = String.valueOf(label);
    }
    if (Trigger.new[0].Name == 'loop') {
        for (String label : new List<String>{'iteration'}) {
            Trigger.new[0].Description = this.LABEL;
            Trigger.new[0].Phone = label;
        }
    }
    Trigger.new[0].Site = label;
}
