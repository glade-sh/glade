trigger NRvDmlControl on Contact (before insert) {
    throw new IllegalArgumentException('GLADE_INT6_TRIGGER_CONTROL');
}
