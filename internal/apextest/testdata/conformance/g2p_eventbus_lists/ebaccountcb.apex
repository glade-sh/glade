String out;
try {
    EventBus.publish(new List<Account>{new Account(Name='Synthetic')}, new Cb());
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
