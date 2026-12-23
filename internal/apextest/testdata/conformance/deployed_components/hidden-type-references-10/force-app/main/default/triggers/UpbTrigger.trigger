trigger UpbTrigger on Account (before insert) {
    UpbHost h = new UpbHost();
    Object o = h.open;
    h.open = null;
    UpbHost.State s;
    s = null;
    h.state('x');
}
