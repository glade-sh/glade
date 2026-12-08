trigger Juniper36CloneVERSION on Account (before insert) {
    if (Juniper36StateVERSION.seed != null) {
        try {
            Juniper36StateVERSION.copy = Juniper36StateVERSION.seed.clone();
        } catch (Exception ex) {
            Juniper36StateVERSION.issue = ex.getTypeName();
        }
    }
}
