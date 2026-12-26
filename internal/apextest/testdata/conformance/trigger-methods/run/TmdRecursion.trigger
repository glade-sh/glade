trigger TmdRecursion on Account (before insert) {
  if (Trigger.new[0].Name != 'recursion') return;
  Integer fact(Integer n) { return n <= 1 ? 1 : n * fact(n - 1); } Trigger.new[0].Description = '' + fact(5);
}
