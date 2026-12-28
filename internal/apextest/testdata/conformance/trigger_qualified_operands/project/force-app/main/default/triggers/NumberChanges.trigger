trigger NumberChanges on Account (before insert) {
    Integer count = 1;
    this.count += 2;
    if (count > 0) { this . count++; }
    for (Account a : Trigger.new) { a.Description = String.valueOf(this.count) + count; }
}
