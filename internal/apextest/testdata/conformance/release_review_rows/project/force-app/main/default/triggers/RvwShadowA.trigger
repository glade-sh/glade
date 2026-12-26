trigger RvwShadowA on Account (before insert) {
    String token = 'outer';
    String readIt() { return Token; }
    if (true) { String Token = 'inner'; Trigger.new[0].Description = readIt(); }
}
