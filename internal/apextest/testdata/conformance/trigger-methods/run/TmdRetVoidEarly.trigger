trigger TmdRetVoidEarly on Account (before insert) {
  if (Trigger.new[0].Name != 'retVoidEarly') return;
  String log = ''; void f(Integer n) { if (n > 1) return; log += n; } f(1); f(2); f(0); Trigger.new[0].Description = log;
}
