trigger G2CompoundIterable on Account (before insert) {
    List<G2Family.Branch> specimens = new List<G2Family.Branch>();
    Boolean verdict = (specimens instanceof Iterable<G2Family.Root>) && true;
}
