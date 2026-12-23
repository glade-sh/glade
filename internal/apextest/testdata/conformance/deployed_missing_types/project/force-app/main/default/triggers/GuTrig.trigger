trigger GuTrig on Account (before insert) {
    List<List<Decimal>> l = new List<List<Decimal>>{new List<Decimal>{2}};
    ++l[0][0];
    Zork z;
}
