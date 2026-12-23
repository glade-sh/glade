trigger TcrAccount on Account (before insert) { TcrHelper.lastValue = TcrHelper.obs(); }
