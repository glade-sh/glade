trigger L2BundleRefuse on ApptBundlePolicy (after update) {
    for (ApptBundlePolicy p : Trigger.new) if (p.Name == 'pol92') p.addError('refused');
}
