package vm

import (
	"sort"

	"github.com/dlclark/regexp2"
)

// Prepared inputs and position tables have bounded per-transaction caches.
// Visible cursors, groups and end flags remain in the Apex Matcher object.
type preparedMatcherCache struct {
	entries       [2]preparedMatcherEntry
	next          int
	positions     map[uint64]*matcherPositionEntry
	positionOrder [8]uint64
	positionNext  int
}

type preparedMatcherEntry struct {
	ref       uint64
	input     string
	checked   bool
	prepared  *preparedMatcherInput
	hasRegion bool
	region    matcherRegionBounds
}

type matcherPositionEntry struct {
	input     string
	positions matcherPositions
	midPair   *matcherMidPairSubject
}

// matcherPositionsFor caches the immutable UTF-16 boundary table by matcher
// identity and subject. Call it only after encountering a non-ASCII boundary.
func matcherPositionsFor(c *preparedMatcherCache, ref uint64, input string) *matcherPositions {
	if c == nil || ref == 0 {
		positions := newMatcherPositions(input)
		return &positions
	}
	entry := c.positions[ref]
	if entry == nil || entry.input != input {
		if entry == nil {
			if c.positions == nil {
				c.positions = make(map[uint64]*matcherPositionEntry)
			}
			delete(c.positions, c.positionOrder[c.positionNext])
			c.positionOrder[c.positionNext] = ref
			c.positionNext = (c.positionNext + 1) % len(c.positionOrder)
		}
		entry = &matcherPositionEntry{input: input, positions: newMatcherPositions(input)}
		c.positions[ref] = entry
	}
	return &entry.positions
}

func matcherMidPairSubjectFor(c *preparedMatcherCache, ref uint64, input string) *matcherMidPairSubject {
	if c == nil || ref == 0 {
		return newMatcherMidPairSubject(input)
	}
	// The position table and the search view have the same identity and
	// subject invalidation rules.
	matcherPositionsFor(c, ref, input)
	entry := c.positions[ref]
	if entry.midPair == nil {
		entry.midPair = newMatcherMidPairSubject(input)
	}
	return entry.midPair
}

type preparedMatcherInput struct {
	runes          []rune
	bytes          []uint32
	units          []uint32
	loneSurrogates bool
}

func (c *preparedMatcherCache) reset() {
	*c = preparedMatcherCache{}
}

func (c *preparedMatcherCache) release() {
	c.entries = [2]preparedMatcherEntry{}
	c.positions = nil
	c.positionOrder = [8]uint64{}
	c.positionNext = 0
}

func (c *preparedMatcherCache) forget(ref uint64) {
	if c == nil {
		return
	}
	delete(c.positions, ref)
	for i, stored := range c.positionOrder {
		if stored == ref {
			c.positionOrder[i] = 0
		}
	}
	for i := range c.entries {
		if c.entries[i].ref == ref {
			c.entries[i] = preparedMatcherEntry{}
		}
	}
}

func (c *preparedMatcherCache) lookup(ref uint64, input string) *preparedMatcherEntry {
	if c == nil || ref == 0 {
		return nil
	}
	for i := range c.entries {
		e := &c.entries[i]
		if e.ref == ref && e.input == input {
			return e
		}
	}
	return nil
}

func (c *preparedMatcherCache) use(ref uint64, input string) *preparedMatcherEntry {
	if c == nil || ref == 0 || len(input) < 8 || len(input) > 64<<10 {
		return nil
	}
	if entry := c.lookup(ref, input); entry != nil {
		if !entry.checked {
			entry.checked = true
			entry.prepared = prepareMatcherInput(input)
		}
		return entry
	}
	e := &c.entries[c.next]
	c.next = (c.next + 1) % len(c.entries)
	*e = preparedMatcherEntry{ref: ref, input: input}
	return e
}

func prepareMatcherInput(text string) *preparedMatcherInput {
	if hasLoneSurrogate(text) {
		return prepareLoneSurrogateMatcherInput(text)
	}
	s := &preparedMatcherInput{runes: []rune(text)}
	if len(s.runes) == len(text) {
		return s // ASCII has identical rune, byte and UTF-16 positions.
	}
	s.bytes = make([]uint32, len(s.runes)+1)
	s.units = make([]uint32, len(s.runes)+1)
	i, count := 0, uint32(0)
	for offset, r := range text {
		s.bytes[i], s.units[i] = uint32(offset), count
		i++
		count += uint32(apexRuneWidth(r))
	}
	s.bytes[i], s.units[i] = uint32(len(text)), count
	return s
}

func prepareLoneSurrogateMatcherInput(text string) *preparedMatcherInput {
	s := &preparedMatcherInput{loneSurrogates: true}
	var units uint32
	for i := 0; i < len(text); {
		r, size := decodeApexRune(text[i:])
		s.runes = append(s.runes, r)
		s.bytes = append(s.bytes, uint32(i))
		s.units = append(s.units, units)
		units += uint32(apexRuneWidth(r))
		i += size
	}
	s.bytes = append(s.bytes, uint32(len(text)))
	s.units = append(s.units, units)
	return s
}

func (s *preparedMatcherInput) runeAtByte(offset int) (int, bool) {
	if offset < 0 {
		return 0, false
	}
	if s.bytes == nil {
		return offset, offset <= len(s.runes)
	}
	at := sort.Search(len(s.bytes), func(i int) bool { return int(s.bytes[i]) >= offset })
	return at, at < len(s.bytes) && int(s.bytes[at]) == offset
}

func (s *preparedMatcherInput) byteAtRune(index int) int {
	if s.bytes == nil {
		return index
	}
	return int(s.bytes[index])
}

func (s *preparedMatcherInput) unitAtRune(index int) int {
	if s.units == nil {
		return index
	}
	return int(s.units[index])
}

func preparedMatcherRegion(e *preparedMatcherEntry, m Value, input string) (matcherRegionBounds, error) {
	if e != nil && e.prepared != nil && e.hasRegion {
		start, end := m.Fields["regionStart"], m.Fields["regionEnd"]
		if start.Kind == ValueInt && end.Kind == ValueInt && start.Int == int64(e.region.startIndex) && end.Int == int64(e.region.endIndex) {
			return e.region, nil
		}
	}
	r, err := matcherRegion(m, input)
	if e != nil && err == nil {
		e.hasRegion, e.region = true, r
	}
	return r, err
}

func preparedMatcherGroupBounds(c *preparedMatcherCache, m Value, input string, group int) (int, int, error) {
	e := c.lookup(m.Ref, input)
	if e == nil || e.prepared == nil {
		return matcherGroupBounds(m, input, group, c)
	}
	start, end, err := matcherGroupByteBounds(m, group)
	if err != nil {
		return 0, 0, err
	}
	if start <= -2 || end <= -2 {
		return matcherGroupBounds(m, input, group, c)
	}
	if start < 0 || end < 0 {
		return -1, -1, nil
	}
	i, okI := e.prepared.runeAtByte(start)
	j, okJ := e.prepared.runeAtByte(end)
	if !okI || !okJ {
		return matcherGroupBounds(m, input, group, c)
	}
	return e.prepared.unitAtRune(i), e.prepared.unitAtRune(j), nil
}

func (p *regexp2Plan) preparedFindObserver() (*regexp2.Regexp, int, error) {
	p.preparedObserverOnce.Do(func() {
		source, slot := regexp2EndObserverSource(p.matchSource, p.re)
		re, err := regexp2.Compile(source, regexp2.None)
		if err == nil {
			re.MatchTimeout = regexp2MatchTimeout
		}
		p.preparedObserverRE, p.preparedObserverSlot, p.preparedObserverErr = re, slot, err
	})
	return p.preparedObserverRE, p.preparedObserverSlot, p.preparedObserverErr
}

func preparedMatcherFind(c *preparedMatcherCache, e *preparedMatcherEntry, m Value, input string, region matcherRegionBounds, startByte int) ([]int, bool, bool, *requireEndProbe, error) {
	if region.startByte != 0 || region.endByte != len(input) {
		return matcherRegexp2FindIndices(m, input, region, startByte)
	}
	var subject *preparedMatcherInput
	if e != nil {
		subject = e.prepared
	}
	loneInput := false
	if subject != nil {
		loneInput = subject.loneSurrogates
	} else {
		loneInput = hasLoneSurrogate(input)
	}
	if !loneInput && (c == nil || matcherUsesFullInputBounds(m)) {
		return matcherRegexp2FindIndices(m, input, region, startByte)
	}
	p, err := matcherRegexp2PlanForInput(m, input)
	if err != nil {
		return nil, false, false, nil, err
	}
	// The shared search window handles grapheme offsets and the linear observer.
	if p.grapheme != nil || p.linear != nil {
		return matcherRegexp2FindIndices(m, input, region, startByte)
	}
	if subject == nil && loneInput {
		subject = prepareLoneSurrogateMatcherInput(input)
	}
	startRune := 0
	if subject != nil {
		var ok bool
		startRune, ok = subject.runeAtByte(startByte)
		if !ok {
			return matcherRegexp2FindIndices(m, input, region, startByte)
		}
	}
	run := func(re *regexp2.Regexp) (*regexp2.Match, error) {
		return searchRegexp2(re, input, func() (*regexp2.Match, error) {
			if subject == nil {
				return re.FindStringMatchStartingAt(input, startByte)
			}
			return re.FindRunesMatchStartingAt(subject.runes, startRune)
		})
	}
	match, err := run(p.re)
	if err != nil {
		return nil, false, false, nil, err
	}
	if match != nil {
		if err := p.checkStackDepth(match); err != nil {
			return nil, false, false, nil, err
		}
	}
	observer, slot, err := p.preparedFindObserver()
	if err != nil {
		return nil, false, false, nil, err
	}
	observation, err := run(observer)
	if err != nil {
		return nil, false, false, nil, err
	}
	hit := false
	if observation != nil {
		g := observation.GroupByNumber(slot)
		hit = g != nil && len(g.Captures) > 0
	}
	if match == nil {
		probeSubject := regexp2SearchInput{text: input}
		endRune := region.endRune
		if loneInput {
			probeSubject.decoded = subject
			endRune = len(subject.runes)
		}
		return nil, p.failedFindHitEnd(hit), false, p.requireEndProbe(probeSubject, startByte, endRune), nil
	}
	if subject == nil {
		idx, err := p.matchByteIndices(input, match, 0)
		req := p.matchRequiresEnd(input, match)
		return idx, hit || req, req, nil, err
	}
	req := p.matchRequiresEndRunes(subject.runes, match)
	return p.preparedMatchByteIndices(subject, match), hit || req, req, nil, nil
}

func (p *regexp2Plan) preparedMatchByteIndices(subject *preparedMatcherInput, match *regexp2.Match) []int {
	indices := make([]int, 0, 2*len(p.publicGroupNumbers))
	for _, num := range p.publicGroupNumbers {
		group := match.GroupByNumber(num)
		if group == nil || len(group.Captures) == 0 {
			indices = append(indices, -1, -1)
			continue
		}
		indices = append(indices, subject.byteAtRune(group.Index), subject.byteAtRune(group.Index+group.Length))
	}
	return indices
}
