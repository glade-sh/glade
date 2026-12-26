trigger TmdMutual on Account (before insert) {
  if (Trigger.new[0].Name != 'mutual') return;
  Boolean even(Integer n) { return n == 0 ? true : odd(n - 1); } Boolean odd(Integer n) { return n == 0 ? false : even(n - 1); } Trigger.new[0].Description = '' + even(4) + even(3);
}
