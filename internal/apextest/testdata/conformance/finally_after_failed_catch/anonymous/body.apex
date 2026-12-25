String trail = '';
Integer zero = 0;
trail += 'callInCatch: ';
try { try { FinRun.fail('first'); } catch (Exception e) { trail += 'catch; '; FinRun.fail('second'); } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'throwInCatch: ';
try { try { FinRun.fail('first'); } catch (Exception e) { trail += 'catch; '; throw new IllegalArgumentException('second'); } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'divideInCatch: ';
try { try { FinRun.fail('first'); } catch (Exception e) { trail += 'catch; '; Integer one = 1 / zero; } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'ownMethodInCatch: ';
try { try { FinRun.fail('first'); } catch (Exception e) { trail += 'catch; '; ownFail('second'); } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'tryCall: ';
try { try { FinRun.fail('first'); } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'tryDivide: ';
try { try { Integer one = 1 / zero; } finally { trail += 'finally; '; } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
trail += 'finallyCalls: ';
try { try { FinRun.fail('first'); } catch (Exception e) { FinRun.fail('second'); } finally { FinRun.fail('from finally'); } trail += 'ended; '; } catch (Exception e) { trail += 'out ' + e.getTypeName() + ' ' + e.getMessage() + '; '; }
trail += '\n';
FinRun.trail = ''; try { FinRun.callInCatch(); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } trail += 'inClass: ' + FinRun.trail + '\n';
static void ownFail(String text) { throw new IllegalArgumentException(text); }
System.assert(false, 'ROWS\n' + trail);
