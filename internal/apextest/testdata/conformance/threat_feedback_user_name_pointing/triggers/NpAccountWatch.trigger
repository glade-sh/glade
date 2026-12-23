trigger NpAccountWatch on Account (before insert) {
    if (Trigger.new[0].Name == 'NpTrigger') { NpState.last = NpState.read(); }
}
