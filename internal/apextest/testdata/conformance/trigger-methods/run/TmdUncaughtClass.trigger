trigger TmdUncaughtClass on Account (before insert) {
  if (Trigger.new[0].Name != 'uncaughtClass') return;
  
  void call() {
    TmdUse.boom();
  }
  call();
}
