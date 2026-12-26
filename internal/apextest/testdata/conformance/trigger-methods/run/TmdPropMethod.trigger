trigger TmdPropMethod on Account (before insert) {
  if (Trigger.new[0].Name != 'propMethod') return;
  String p { get; private set; } void f() { p = 'm'; } f(); Trigger.new[0].Description = p;
}
