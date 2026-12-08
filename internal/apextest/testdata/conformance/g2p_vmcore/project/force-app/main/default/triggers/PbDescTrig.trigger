trigger PbDescTrig on Account (before insert) {
    Pb_trig.record();
}
