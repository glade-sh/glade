trigger CtsAccount on Account (before insert) { CtsHelper.lastValue = CtsHelper.obs(); }
