trigger TmdUncaught on Account (before insert) {
  if (Trigger.new[0].Name != 'uncaught') return;
  
  void three() {
    Integer z = 1 / 0;
  }
  void two() {
    three();
  }
  two();
}
