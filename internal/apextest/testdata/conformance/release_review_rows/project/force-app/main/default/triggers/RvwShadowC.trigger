trigger RvwShadowC on Opportunity (before insert) {
    String token = 'outer';
    String readIt() { return Token; }
    if (true) { Trigger.new[0].Description = readIt(); }
}
