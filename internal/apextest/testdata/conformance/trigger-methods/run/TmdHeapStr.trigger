trigger TmdHeapStr on Account (before insert) {
  if (Trigger.new[0].Name != 'heapStr') return;
  String big(Integer n) { return 'x'.repeat(n); } Trigger.new[0].Description = '' + big(300).length();
}
