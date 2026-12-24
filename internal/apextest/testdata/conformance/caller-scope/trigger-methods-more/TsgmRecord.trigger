trigger TsgmRecord on Asset (before insert) {
  Asset first = Trigger.new[0]; Map<String, String> bag = new Map<String, String>{ 'k' => 'v' }; void rd() { first.Description = first.Name + bag.get('k') + bag.size() + Trigger.new.size(); } rd();
}
