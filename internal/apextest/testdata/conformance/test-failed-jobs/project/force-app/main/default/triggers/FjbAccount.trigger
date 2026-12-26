trigger FjbAccount on Account (after insert) {
  List<Contact> out = new List<Contact>();
  for (Account a : Trigger.new) { if (a.Name.startsWith('trg')) { out.add(new Contact(LastName = 'con' + a.Name, AccountId = a.Id)); } }
  insert out;
}
