trigger ObAccount on Account (after insert) { List<OutboundEngagementTmplView> r = [SELECT Id FROM OutboundEngagementTmplView]; ObState.out = 'trigger:' + r.size(); }
