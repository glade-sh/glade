package vm

import (
	"fmt"
	"strings"

	nethtml "golang.org/x/net/html"
)

type pdfInlineImage struct {
	width, height int
	platform      bool
}

func (p *pdfTextLayout) placeImage(node *nethtml.Node, inline int32) bool {
	hasSource := false
	platform := false
	for _, attr := range node.Attr {
		if attr.Key != "src" {
			continue
		}
		hasSource = true
		switch strings.TrimSpace(attr.Val) {
		case "":
			p.hasLocalImage = true
			return false
		case "/img/logo190.png":
			if p.platformImage == nil {
				p.platformImage = readPDFImage("pdf_assets/img/logo190.png")
			}
			platform = p.platformImage != nil
		}
		break
	}
	intrinsicWidth, intrinsicHeight := 48*pdfPixelDots, 48*pdfPixelDots
	if platform {
		intrinsicWidth = p.platformImage.width * pdfPixelDots
		intrinsicHeight = p.platformImage.height * pdfPixelDots
	} else {
		p.hasLocalImage = true
	}
	width, height := pdfImageSize(node, intrinsicWidth, intrinsicHeight)
	availableWidth := p.width - 2*(p.margin+p.bodyInset+p.paragraphInset)
	availableHeight := p.height - 2*p.margin - p.bodyInset
	if availableWidth < 1 || availableHeight < 1 {
		return false
	}
	if width > availableWidth {
		height = height * availableWidth / width
		width = availableWidth
	}
	if height > availableHeight {
		width = width * availableHeight / height
		height = availableHeight
	}
	if height < 1 || (width < 1 && hasSource) {
		return false
	}
	p.useStyledWriter = p.useStyledWriter || !hasSource
	face := pdfTextFace{inline: inline, image: &pdfInlineImage{width: width, height: height, platform: platform}}
	p.line = append(p.line, pdfGlyph{char: pdfSoftBreak}, pdfGlyph{pdfTextFace: face}, pdfGlyph{char: pdfSoftBreak})
	return true
}

func pdfImageSize(node *nethtml.Node, intrinsicWidth, intrinsicHeight int) (width, height int) {
	var widthAttr, heightAttr, style string
	for _, attr := range node.Attr {
		switch attr.Key {
		case "width":
			widthAttr = attr.Val
		case "height":
			heightAttr = attr.Val
		case "style":
			style = attr.Val
		}
	}
	props := pdfProperties(style)
	width, hasWidth := pdfImageDimension(widthAttr, props["width"])
	height, hasHeight := pdfImageDimension(heightAttr, props["height"])
	switch {
	case hasWidth && hasHeight:
		return width, height
	case hasWidth:
		return width, width * intrinsicHeight / intrinsicWidth
	case hasHeight:
		return height * intrinsicWidth / intrinsicHeight, height
	default:
		return intrinsicWidth, intrinsicHeight
	}
}

func pdfImageDimension(attribute, style string) (int, bool) {
	if size, ok := pdfMarginDots(style); ok {
		return size, true
	}
	attribute = strings.TrimSpace(strings.ToLower(attribute))
	if !strings.HasSuffix(attribute, "px") {
		attribute += "px"
	}
	return pdfMarginDots(attribute)
}

func pdfMissingImageObject(number int) pdfObject {
	const width, height = 48, 48
	base := fmt.Sprintf("/Type/XObject/Subtype/Image/Width %d/Height %d/BitsPerComponent 8", width, height)
	// Draw a small indexed missing-image icon without loading the URL.
	pixels := make([]byte, width*height)
	for y := 8; y < height-8; y++ {
		for x := 8; x < width-8; x++ {
			switch {
			case x == 8 || y == 8 || x == width-9 || y == height-9:
				pixels[y*width+x] = 1
			case x == y || x+y == width-1:
				pixels[y*width+x] = 2
			}
		}
	}
	return pdfFlateObject(number, base+"/ColorSpace[/Indexed/DeviceRGB 2 <ffffff737373b02020>]", pixels)
}
