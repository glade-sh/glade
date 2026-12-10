package vm

const pdfParagraphMargin = 358

func (p *pdfTextLayout) newPage() {
	p.pages = append(p.pages, nil)
	p.nextTop = 0
}

func (p *pdfTextLayout) placeBlock(lines []pdfLine) {
	blockMargin := p.blockGap
	p.nextTop += blockMargin
	p.blockGap = 0
	for len(lines) > 0 {
		last := len(p.pages) - 1
		pageHeight := p.height - 2*p.margin
		remaining := pageHeight - p.nextTop
		fit := 0
		for fit < len(lines) {
			h := lines[fit].nativeHeight()
			if h > remaining {
				break
			}
			remaining -= h
			fit++
		}
		take := fit
		if take < len(lines) {
			// When only a widow would remain, carry the final two fitting
			// lines with it. Move an orphaned first line with its block.
			const minFragment = 2
			if len(lines)-take < minFragment {
				take = max(0, take-minFragment)
			}
			if take < minFragment && len(p.pages[last]) != 0 {
				take = 0
			}
			if take == 0 && len(p.pages[last]) == 0 {
				take = max(1, min(len(lines), fit))
			}
		}
		for _, line := range lines[:take] {
			h := line.nativeHeight()
			if !p.nativeBlobLayout && p.nextTop > 0 && p.nextTop+h > pageHeight {
				p.newPage()
			}
			placed := pdfPageLine{pdfLine: line, top: p.nextTop, left: p.paragraphInset}
			last = len(p.pages) - 1
			p.pages[last] = append(p.pages[last], placed)
			p.nextTop += h
			// The page clip exposes successive slices of a Visualforce line
			// that is taller than the printable area of a fresh sheet.
			for !p.nativeBlobLayout && p.nextTop > pageHeight {
				placed.top -= pageHeight
				p.newPage()
				last++
				p.pages[last] = append(p.pages[last], placed)
				p.nextTop = placed.top + h
			}
		}
		lines = lines[take:]
		if len(lines) > 0 {
			p.newPage()
			// A block pushed by its orphan keeps its top margin. A
			// continuation or a break after the margin starts at the top.
			if take == 0 && fit > 0 && blockMargin > 0 {
				p.nextTop = blockMargin
			}
		}
		blockMargin = 0
	}
}
