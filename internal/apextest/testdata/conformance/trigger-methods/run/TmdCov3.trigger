trigger TmdCov3 on Account (before insert) {
  if (Trigger.new[0].Name != 'cov3') return;
  
  void onlyDeclared() {
    System.debug('x');
  }
}
