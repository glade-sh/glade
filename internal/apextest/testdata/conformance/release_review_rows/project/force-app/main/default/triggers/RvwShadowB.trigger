trigger RvwShadowB on Contact (before insert) {
    String token = 'outer';
    String readIt() { return TOKEN; }
    if (true) { String Token = 'inner'; Trigger.new[0].Description = readIt(); }
}
