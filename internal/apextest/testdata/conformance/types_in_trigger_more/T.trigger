trigger T on Account (before insert) {
    String mode = Trigger.new[0].Name;
    class Box { public Integer n = 2; }
    if (mode == 'identity') {
        Object local = new Box();
        Object other = T.make();
        Type f = Type.forName('T.Box');
        Keep.log = new Box().n + ':' + Box.class.getName() + ':' + (local instanceof Box) + ':' +
            (other instanceof Box) + ':' + (f == null ? 'null' : f.getName() + ':' + (f == Box.class)) +
            '|' + T.check(local) + '|' + T.check(other);
    }
}
