trigger HitInner on Contact (before insert, after insert) {
    Integer now=Limits.getHeapSize();
    if(HitSeen.active) HitSeen.figures.add(now);
}
