trigger WriteScope on Account (before insert) {
    String mode = Trigger.new[0].Name;
    Integer reads = 0;
    Account backing = new Account(Parent = new Account());
    Account p { get { reads++; return backing; } }
    Keep.Bucket bag = new Keep.Bucket();
    Keep.Bucket q { get { reads++; return bag; } }
    Integer count;
    Integer n { get { reads++; return count; } set { count = value; } }
    if (mode == 'writes') {
        count = 7;
        p.Description = 'x';
        Keep.log = reads + ':' + backing.Description;
        p.Parent.Name = 'y';
        Keep.log += '|' + reads + ':' + backing.Parent.Name;
        q.entries.add('z');
        Keep.log += '|' + reads + ':' + bag.entries[0];
        n += 1;
        Keep.log += '|' + reads + ':' + count;
    }
}
